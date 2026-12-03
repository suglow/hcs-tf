package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hcs-tf/internal/repair"
)

func TestReleaseGateECSRequiresFlavor(t *testing.T) {
	const base = `{"schema_version":1,"name":"web","resources":[{"logical_id":"web","type":"hcs_ecs_compute_instance","arguments":{"name":"web","image_id":"image"FLAVOR},"blocks":{"network":[{"uuid":"test-network"}]}}]}`
	for _, tc := range []struct {
		name, fields string
		exit         int
	}{
		{"absent", "", 1},
		{"blank", `,"flavor_id":" "`, 1},
		{"null", `,"flavor_id":null`, 1},
		{"blank primary masks alias", `,"flavor_id":" ","flavor_name":"tenant-flavor"`, 1},
		{"fixed", `,"flavor_id":"tenant-flavor"`, 0},
		{"provider alias", `,"flavor_name":"tenant-flavor"`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := writeGenerateSpec(t, strings.Replace(base, "FLAVOR", tc.fields, 1))
			var out bytes.Buffer
			code := run([]string{"generate", "--bundle", catalogRoot, "--spec", spec, "--out", filepath.Join(t.TempDir(), "project")}, &out)
			if code != tc.exit || code != 0 && !strings.Contains(out.String(), "flavor_id") {
				t.Fatalf("generate exit %d: %s", code, &out)
			}
		})
	}
}

func TestReleaseGateRepairPreservesApprovedBindings(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run the real Terraform mock plan")
	}
	const approved = `{"schema_version":1,"name":"web","variables":{"from":{"type":"number"},"to":{"type":"number"}},"resources":[
{"logical_id":"web","type":"hcs_networking_secgroup","arguments":{"name":"web"}},
{"logical_id":"edge","type":"hcs_vpc","arguments":{"name":"edge","cidr":"10.0.0.0/16"}},
{"logical_id":"ingress","type":"hcs_networking_secgroup_rule","arguments":{"direction":"ingress","ethertype":"IPv4","protocol":"tcp","remote_ip_prefix":"0.0.0.0/0","security_group_id":{"$ref":"web.id"},"port_range_min":{"$var":"from"},"port_range_max":{"$var":"to"}}}
]}`
	for _, tc := range []struct{ name, before, after, diagnostic string }{
		{"swapped equal mock values", `"port_range_min":{"$var":"from"},"port_range_max":{"$var":"to"}`, `"port_range_min":{"$var":"to"},"port_range_max":{"$var":"from"}`, "port_range_max"},
		{"extra unapproved setting", `"cidr":"10.0.0.0/16"`, `"cidr":"10.0.0.0/16","secondary_cidrs":["172.16.0.0/16"]`, "secondary_cidrs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			golden := writeGenerateSpec(t, approved)
			session := filepath.Join(t.TempDir(), "session")
			code, _, raw := runRealAcceptanceRepair(t, root, "init", "--expected-spec", golden, "--intent", "Keep the approved ports and ingress configuration", "--out", session)
			if code != 0 {
				t.Fatalf("repair init exited %d: %s", code, raw)
			}
			wrong := writeGenerateSpec(t, strings.Replace(approved, tc.before, tc.after, 1))
			code, result, raw := runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", wrong)
			if code != 1 || result.Status != repair.StatusNeedsRepair || !strings.Contains(string(raw), tc.diagnostic) {
				t.Fatalf("repair accepted the wrong candidate (exit %d): %s", code, raw)
			}
			code, result, raw = runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", golden)
			if code != 0 || result.Status != repair.StatusPassed || result.Round != 2 {
				t.Fatalf("repair rejected the corrected candidate (exit %d): %s", code, raw)
			}
		})
	}
}

func TestReleaseGateRejectsUnapprovedDefaultChanges(t *testing.T) {
	for _, tc := range []struct {
		name, declarations, approved, defaults, reason string
		code, checked                                  int
	}{
		{"approved original", `variable "system_disk_size" { default = 40 }`, "{}", `{"system_disk_size":40}`, "", 0, 0},
		{"drift", `variable "system_disk_size" { default = 80 }`, "{}", `{"system_disk_size":40}`, "default_mismatch", 1, 0},
		{"old record omitted approval", `variable "system_disk_size" { default = 80 }`, "{}", "", "unapproved_default", 1, 0},
		{"removed default", `variable "system_disk_size" { type = number }`, "{}", `{"system_disk_size":40}`, "missing_default", 1, 0},
		{"existing all-explicit snapshot", "variable \"region\" {}\n", `{"region":"demo"}`, "", "", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var flags []string
			if tc.defaults != "" {
				flags = []string{"--confirmed-defaults", writeGenerateSpec(t, tc.defaults)}
			}
			tfvars := ""
			if tc.checked != 0 {
				tfvars = `region = "demo"`
			}
			checkDeliveryFixture(t, map[string]string{"variables.tf": tc.declarations, "terraform.tfvars": tfvars}, tc.approved, tc.code, tc.reason, tc.checked, flags...)
		})
	}
}

func TestReleaseGateChecksSubnetsByVpcIdentity(t *testing.T) {
	const groups = `[
{"region":"east","project_id":"project-a","existing_vpc_id":"shared","vpc_cidr":"10.0.0.0/16","vpc_subnets":[{"subnet_cidr":"10.0.7.0/24"}]},
{"region":"east","project_id":"project-a","vpc_id":"PARENT","vpc_cidr":"10.0.0.0/16","vpc_subnets":[{"subnet_cidr":"10.0.7.0/25"}]}
]`
	for _, tc := range []struct {
		name, values, rule, field string
	}{
		{"same ID across groups", strings.Replace(groups, "PARENT", "shared", 1), "subnet_overlap", `vpc[1].vpc_subnets[0].subnet_cidr`},
		{"distinct ID", strings.Replace(groups, "PARENT", "another", 1), "", ""},
		{"distinct project", strings.Replace(strings.Replace(groups, "PARENT", "shared", 1), `"project_id":"project-a","vpc_id"`, `"project_id":"project-b","vpc_id"`, 1), "", ""},
		{"matching ID with display name", `[{"vpc_id":"blue","vpc_cidr":"10.0.0.0/16","vpc_subnets":[{"vpc_id":"blue","vpc_name":"display","subnet_cidr":"192.168.42.0/24"}]}]`, "subnet_outside_vpc", `vpc[0].vpc_subnets[0].subnet_cidr`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			approved := `{"vpc":` + tc.values + "}"
			var out bytes.Buffer
			code := run([]string{"inputs", "network", "--values", writeGenerateSpec(t, approved)}, &out)
			var result struct {
				Status string
				Issues []struct{ Rule, Path string }
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			wantCode, reason := 0, ""
			if tc.rule != "" {
				wantCode, reason = 1, "invalid_network"
				if code != 1 || len(result.Issues) != 1 || result.Issues[0].Rule != tc.rule || result.Issues[0].Path != tc.field {
					t.Errorf("intake returned exit %d: %s", code, &out)
				}
			} else if code != 0 || result.Status != "passed" {
				t.Errorf("intake returned exit %d: %s", code, &out)
			}
			checkDeliveryFixture(t, map[string]string{"variables.tf": `variable "vpc" {}`, "terraform.tfvars": "vpc = " + tc.values}, approved, wantCode, reason, 1)
		})
	}
}
