package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"hcs-tf/internal/repair"
)

func TestRepairRejectsUnconfirmedResources(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	confirmed := writeGenerateSpec(t, webServiceSpec)
	var spec struct {
		SchemaVersion int               `json:"schema_version"`
		Name          string            `json:"name"`
		Variables     json.RawMessage   `json:"variables"`
		Resources     []json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal([]byte(webServiceSpec), &spec); err != nil {
		t.Fatal(err)
	}
	spec.Resources = append(spec.Resources, json.RawMessage(`{
		"logical_id":"extra_https",
		"type":"hcs_networking_secgroup_rule",
		"arguments":{"security_group_id":{"$ref":"web.id"},"direction":"ingress","ethertype":"IPv4","protocol":"tcp","port_range_min":443,"port_range_max":443,"remote_ip_prefix":"0.0.0.0/0"}
	}`))
	candidate, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	session := filepath.Join(t.TempDir(), "session")
	if code, _, raw := runRealAcceptanceRepair(t, root, "init", "--expected-spec", confirmed, "--intent", "Manage exactly one TCP 80 ingress rule", "--out", session); code != 0 {
		t.Fatalf("init exit %d: %s", code, raw)
	}
	code, result, raw := runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", writeGenerateSpec(t, string(candidate)))
	if code != 1 || result.Stage != "spec" || result.Status != repair.StatusNeedsRepair || !strings.Contains(result.Detail, "hcs_networking_secgroup_rule.extra_https") {
		t.Fatalf("unconfirmed rule exit %d: %s", code, raw)
	}
	code, result, raw = runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", confirmed)
	if code != 0 || result.Round != 2 || result.Validation.Passed != 1 {
		t.Fatalf("restored confirmed topology exit %d: %s", code, raw)
	}
}

func TestRepairEnforcesConfirmedScalarInputs(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	for _, tc := range []struct{ name, from, to, diagnostic string }{
		{"port range", ": 80,", ": 443,", "port_range_min"},
		{"ingress source", "0.0.0.0/0", "10.0.0.0/8", "remote_ip_prefix"},
		{"image input", `"$var": "image_id"`, `"$var": "flavor_id"`, "image_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Terraform accepts a string representation for a numeric attribute.
			confirmed := writeGenerateSpec(t, strings.ReplaceAll(webServiceSpec, ": 80,", `: "80",`))
			session := filepath.Join(t.TempDir(), "session")
			code, _, out := runRealAcceptanceRepair(t, root, "init", "--expected-spec", confirmed, "--intent", "Preserve approved network policy and ECS inputs", "--out", session)
			if code != 0 {
				t.Fatalf("init exit %d: %s", code, out)
			}
			changed := writeGenerateSpec(t, strings.ReplaceAll(webServiceSpec, tc.from, tc.to))
			code, result, out := runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", changed)
			if code != 1 || result.Status != repair.StatusNeedsRepair || result.Stage != "test" || !strings.Contains(string(out), tc.diagnostic) {
				t.Fatalf("changed %s exit %d: %s", tc.name, code, out)
			}
			equivalent := writeGenerateSpec(t, webServiceSpec)
			code, result, out = runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", equivalent)
			if code != 0 || result.Status != repair.StatusPassed || result.Validation.Passed != 1 {
				t.Fatalf("restored %s exit %d: %s", tc.name, code, out)
			}
		})
	}
}

func TestRepairRejectsChangedExternalVPCBinding(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	for _, tc := range []struct {
		name, variables, confirmed, wrong string
	}{
		{"fixed ID", "", `"11111111-1111-4111-8111-111111111111"`, `"22222222-2222-4222-8222-222222222222"`},
		{"scalar variable", `"variables":{"vpc_a":{"type":"string"},"vpc_b":{"type":"string"}},`, `{"$var":"vpc_a"}`, `{"$var":"vpc_b"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := strings.Replace(vpcSubnetSpec, `"resources":`, tc.variables+`"resources":`, 1)
			binding := regexp.MustCompile(`\{\s*"\$ref":\s*"edge.id"\s*\}`)
			if !binding.MatchString(spec) {
				t.Fatal("fixture does not contain the expected subnet binding")
			}
			confirmed := writeGenerateSpec(t, binding.ReplaceAllLiteralString(spec, tc.confirmed))
			wrong := writeGenerateSpec(t, binding.ReplaceAllLiteralString(spec, tc.wrong))
			session := filepath.Join(t.TempDir(), "session")
			code, result, out := runRealAcceptanceRepair(t, root, "init", "--expected-spec", confirmed, "--intent", "Use the confirmed existing VPC", "--out", session)
			if code != 0 || result.Status != repair.StatusReady {
				t.Fatalf("repair init exit %d: %s", code, out)
			}
			code, result, out = runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", wrong)
			if code != 1 || result.Stage != "test" || result.Status != repair.StatusNeedsRepair {
				t.Fatalf("wrong external VPC exit %d: %s", code, out)
			}
			code, result, out = runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", confirmed)
			if code != 0 || result.Status != repair.StatusPassed || result.Validation.Passed != 1 {
				t.Fatalf("corrected VPC exit %d: %s", code, out)
			}
		})
	}
}

func TestRepairContinuesAfterCandidateInputFailure(t *testing.T) {
	for _, tc := range []struct{ stage, spec string }{
		{"spec", `{"typo":true}`},
		{"generate", strings.Replace(vpcSubnetSpec, `"cidr": "10.40.1.0/24",`, "", 1)},
	} {
		t.Run(tc.stage, func(t *testing.T) {
			confirmed, session := initializeRepairSession(t, t.TempDir())
			bad := writeGenerateSpec(t, tc.spec)
			code, result, out := runAcceptanceRepair(t, "run", "--session", session, "--spec", bad)
			if code != 1 || result.Status != repair.StatusNeedsRepair || result.Stage != tc.stage || result.Round != 1 {
				t.Errorf("invalid candidate exit %d: %s", code, out)
			}
			code, result, out = runAcceptanceRepair(t, "run", "--session", session, "--spec", confirmed)
			if code != 0 || result.Status != repair.StatusPassed || result.Round != 2 {
				t.Fatalf("corrected candidate exit %d: %s", code, out)
			}
			handoff := readRepairHandoff(t, result.Handoff)
			failed := handoff.Rounds[0]
			data, err := os.ReadFile(failed.Spec)
			if err != nil || string(data) != tc.spec || failed.Validation.Stage != tc.stage ||
				failed.Validation.Detail == "" || failed.DiagnosticFingerprint == "" ||
				failed.Report == "" || failed.RunID == "" {
				t.Fatalf("failed round did not retain its evidence: %+v (%v)", failed, err)
			}
			if _, err := os.Stat(failed.Report); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRepairRejectsLegacyAssertionMissingConfirmedBinding(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	binding := regexp.MustCompile(`\{\s*"\$ref":\s*"edge.id"\s*\}`)
	spec := writeGenerateSpec(t, binding.ReplaceAllLiteralString(vpcSubnetSpec, `"11111111-1111-4111-8111-111111111111"`))
	output := filepath.Join(t.TempDir(), "session")
	code, result, raw := runRealAcceptanceRepair(t, root, "init", "--expected-spec", spec, "--intent", "Keep the existing VPC", "--out", output)
	if code != 0 || result.Status != repair.StatusReady {
		t.Fatalf("repair init exit %d: %s", code, raw)
	}
	session := readRepairHandoff(t, filepath.Join(output, "session.json"))
	testBytes, err := os.ReadFile(session.ConfirmedAssertion)
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)\n  assert \{\n[^}]*?hcs_vpc_subnet\.application\.vpc_id[^}]*?\n  \}\n`)
	legacy := block.ReplaceAll(testBytes, nil)
	if bytes.Equal(testBytes, legacy) {
		t.Fatal("expected current confirmation to contain the VPC binding assertion")
	}
	if err = os.WriteFile(session.ConfirmedAssertion, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	session.ConfirmedAssertionSHA256 = dataSHA256(legacy)
	if err = persistRepairSession(output, session); err != nil {
		t.Fatal(err)
	}
	code, result, raw = runRealAcceptanceRepair(t, root, "run", "--session", output, "--spec", spec)
	if code != 2 || result.Stage != "workspace" || !strings.Contains(result.Detail, "repair init") {
		t.Fatalf("legacy confirmation was accepted: exit %d: %s", code, raw)
	}
}

func TestRepairInitPersistsUndecodableConfirmedSpec(t *testing.T) {
	const raw = `{"schema_version":1,"unexpected":null}`
	session := filepath.Join(t.TempDir(), "session")
	code, result, out := runAcceptanceRepair(t, "init", "--expected-spec", writeGenerateSpec(t, raw), "--intent", "Confirmed input", "--out", session)
	if code != 1 || result.Status != repair.StatusHandoff || result.HandoffReason != repair.ReasonExpectedSpecFailed {
		t.Fatalf("repair init exit %d: %s", code, out)
	}
	handoff := readRepairHandoff(t, result.Handoff)
	data, err := os.ReadFile(handoff.ConfirmedSpec)
	if err != nil || string(data) != raw || handoff.ExpectedValidation.Stage != "spec" ||
		!strings.Contains(handoff.ExpectedValidation.Detail, "unexpected") {
		t.Fatalf("handoff did not preserve the raw spec and decode error: %+v (%v)", handoff, err)
	}
}

func TestRepairStopsAfterReorderingSameIncorrectSecurityGroupSet(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	const ids = `[{"$ref":"web.id"}]`
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(webServiceSpec)); err != nil {
		t.Fatal(err)
	}
	confirmed := compact.String()
	if !strings.Contains(confirmed, ids) {
		t.Fatal("fixture does not contain the expected security group ref")
	}
	session := filepath.Join(t.TempDir(), "session")
	code, result, out := runRealAcceptanceRepair(t, root, "init", "--expected-spec", writeGenerateSpec(t, confirmed), "--intent", "Keep the confirmed group", "--out", session)
	if code != 0 || result.Status != repair.StatusReady {
		t.Fatalf("repair init exit %d: %s", code, out)
	}
	const a = `"11111111-1111-4111-8111-111111111111"`
	const b = `"22222222-2222-4222-8222-222222222222"`
	first := strings.Replace(confirmed, ids, "["+a+","+b+"]", 1)
	second := strings.Replace(confirmed, ids, "["+b+","+a+","+b+"]", 1)
	code, result, out = runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", writeGenerateSpec(t, first))
	if code != 1 || result.Stage != "test" || result.Status != repair.StatusNeedsRepair {
		t.Fatalf("round 1 exit %d: %s", code, out)
	}
	code, result, out = runRealAcceptanceRepair(t, root, "run", "--session", session, "--spec", writeGenerateSpec(t, second))
	if code != 1 || result.Round != 2 || result.HandoffReason != repair.ReasonRepeatedDiagnostic {
		t.Fatalf("round 2 exit %d: %s", code, out)
	}
}
