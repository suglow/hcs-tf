package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReviewNetworkAnswers(t *testing.T) {
	for _, tc := range []struct{ name, values, issue, pending, path string }{
		{"valid", `{"vpc_cidr":"10.0.0.0/16","subnet_cidr":"10.0.2.0/24","gateway_ip":"10.0.2.254"}`, "", "", ""},
		{"wider than parent", `{"vpc_cidr":"10.0.0.0/24","subnet_cidr":"10.0.0.0/16"}`, "subnet_outside_vpc", "", "subnet_cidr"},
		{"gateway outside", `{"application_subnets":{"web":{"cidr":"10.1.1.0/24","gateway_ip":"10.1.2.1"}}}`, "gateway_outside_subnet", "vpc_range_unknown", `application_subnets["web"].gateway_ip`},
		{"missing subnet", `{"gateway_ip":"10.0.1.1"}`, "", "subnet_range_unknown", ""},
		{"host bits", `{"subnet_cidr":"10.0.0.3/24"}`, "cidr_has_host_bits", "", "subnet_cidr"},
		{"invalid prefix", `{"vpc_cidr":"10.0.0.0/33"}`, "invalid_ipv4_cidr", "", "vpc_cidr"},
		{"bad gateway", `{"subnet_gateway_ip":"2001:db8::1"}`, "invalid_ipv4_gateway", "", "subnet_gateway_ip"},
		{"network address", `{"subnet_cidr":"10.1.0.0/28","gateway_ip":"10.1.0.0"}`, "gateway_reserved", "vpc_range_unknown", "gateway_ip"},
		{"broadcast address", `{"subnet_cidr":"10.1.0.0/28","gateway_ip":"10.1.0.15"}`, "gateway_reserved", "vpc_range_unknown", "gateway_ip"},
		{"subnet too small", `{"subnet_cidr":"10.0.1.0/29"}`, "subnet_prefix_too_long", "", "subnet_cidr"},
		{"secondary range", `{"vpc_cidr":"10.0.0.0/16","vpc_secondary_cidrs":["192.168.0.0/16"],"subnet_cidr":"192.168.1.0/24"}`, "", "", ""},
		{"same vpc overlap", `{"vpc":[{"vpc_cidr":"10.0.0.0/16","vpc_subnets":[{"subnet_cidr":"10.0.1.0/24"},{"subnet_cidr":"10.0.1.0/25"}]}]}`, "subnet_overlap", "", "vpc[0].vpc_subnets[1].subnet_cidr"},
		{"separate vpcs", `{"vpc":[{"vpc_cidr":"10.0.0.0/16","vpc_subnets":[{"subnet_cidr":"10.0.1.0/24"}]},{"vpc_cidr":"10.0.0.0/16","vpc_subnets":[{"subnet_cidr":"10.0.1.0/24"}]}]}`, "", "", ""},
		{"unmapped input", `{"unrelated":"redacted"}`, "", "no_network_fields", ""},
		{"unknown subnet object", `{"vpc_cidr":"10.0.0.0/16","vpc_subnets":{"web":{"custom_network":"10.1.1.0/24"}}}`, "", "subnet_range_unknown", ""},
		{"unmapped subnet collection", `{"vpc_cidr":"10.0.0.0/16","vpc_subnets":"from_external_source"}`, "", "unmapped_network_shape", ""},
		{"single vpc object", `{"vpc":{"vpc_cidr":"10.0.0.0/16","vpc_subnets":{"web":{"subnet_cidr":"10.1.1.0/24"}}}}`, "subnet_outside_vpc", "", `vpc.vpc_subnets["web"].subnet_cidr`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "answers.json")
			if err := os.WriteFile(path, []byte(tc.values), 0600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			code := run([]string{"inputs", "network", "--values", path, "--json"}, &out)
			var result struct {
				Status          string
				Issues, Pending []struct{ Rule, Path string }
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if tc.issue != "" {
				if code != 1 || result.Status != "failed" || len(result.Issues) != 1 || result.Issues[0].Rule != tc.issue || result.Issues[0].Path != tc.path {
					t.Fatalf("exit=%d %s", code, out.String())
				}
			} else if code != 0 || len(result.Issues) != 0 {
				t.Fatalf("exit=%d %s", code, out.String())
			}
			if tc.pending != "" {
				if len(result.Pending) != 1 || result.Pending[0].Rule != tc.pending {
					t.Fatalf("pending: %s", out.String())
				}
				if tc.issue == "" && result.Status != "pending" {
					t.Fatalf("status: %s", out.String())
				}
			} else if tc.issue == "" && (result.Status != "passed" || len(result.Pending) != 0) {
				t.Fatalf("status: %s", out.String())
			}
		})
	}
}

func TestInputsRejectsApprovedButInvalidNetwork(t *testing.T) {
	checkDeliveryFixture(t, map[string]string{"variables.tf": "variable \"gateway_ip\" {}\nvariable \"subnet_cidr\" {}\n", "terraform.tfvars": "subnet_cidr = \"10.1.0.0/24\"\ngateway_ip = \"10.2.0.1\"\n"}, `{"subnet_cidr":"10.1.0.0/24","gateway_ip":"10.2.0.1"}`, 1, "invalid_network", 0)
}

func TestNetworkReviewKeepsExplicitVpcBindingsSeparate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "answers.json")
	values := `{"existing_vpc_id":"blue","vpc_cidr":"10.0.0.0/16","application_subnets":{"web":{"vpc_id":"blue","cidr":"10.0.1.0/24"},"batch":{"vpc_id":"green","cidr":"192.168.3.0/24"}}}`
	if err := os.WriteFile(file, []byte(values), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := run([]string{"inputs", "network", "--values", file}, &out); code != 0 || !bytes.Contains(out.Bytes(), []byte("vpc_range_unknown")) || !bytes.Contains(out.Bytes(), []byte("pending")) {
		t.Fatalf("exit=%d %s", code, out.String())
	}
}

func TestDeliveryChecksNetworkDefaults(t *testing.T) {
	checkDeliveryFixture(t, map[string]string{"variables.tf": "variable \"subnet_cidr\" { default = \"10.0.1.0/24\" }\nvariable \"gateway_ip\" { default = \"10.0.2.1\" }\n", "terraform.tfvars": ""}, "{}", 1, "invalid_network", 0, "--confirmed-defaults", writeGenerateSpec(t, `{"subnet_cidr":"10.0.1.0/24","gateway_ip":"10.0.2.1"}`))
}
