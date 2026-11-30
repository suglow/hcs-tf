package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hcs-tf/internal/repair"
)

type repairAcceptanceRuntime struct{}

func (repairAcceptanceRuntime) configure(string) error {
	return nil
}

func (repairAcceptanceRuntime) exec(_ context.Context, dir string, args ...string) ([]byte, []byte, error) {
	switch args[0] {
	case "fmt", "init":
		return nil, nil, nil
	case "validate":
		return []byte(`{"format_version":"1.0","valid":true,"error_count":0,"warning_count":0,"diagnostics":[]}`), nil, nil
	case "test":
		main, err := os.ReadFile(filepath.Join(dir, "main.tf"))
		if err != nil {
			return nil, nil, err
		}
		if strings.Contains(string(main), "hcs_vpc.edge.id") {
			return []byte(`{"type":"test_summary","test_summary":{"status":"pass","passed":1,"failed":0,"errored":0,"skipped":0}}`), nil, nil
		}
		diagnostic := `{"severity":"error","summary":"Test assertion failed","detail":"application.vpc_id must reference edge.id","address":"hcs_vpc_subnet.application"}`
		return []byte(
			`{"type":"diagnostic","diagnostic":` + diagnostic + "}\n" +
				`{"type":"test_summary","test_summary":{"status":"fail","passed":0,"failed":1,"errored":0,"skipped":0}}`,
		), nil, errors.New("exit status 1")
	default:
		return nil, nil, errors.New("unexpected Terraform stage " + args[0])
	}
}

func repairAcceptanceRuntimeLoader() func(string) (terraformRuntime, error) {
	return func(string) (terraformRuntime, error) {
		return repairAcceptanceRuntime{}, nil
	}
}

func runAcceptanceRepair(t *testing.T, args ...string) (int, repairCommandResult, []byte) {
	t.Helper()
	var out bytes.Buffer
	code := runRepairWithRuntime(args, &out, "", catalogRoot, repairAcceptanceRuntimeLoader())
	if !json.Valid(out.Bytes()) {
		t.Fatalf("invalid repair JSON: %s", out.String())
	}
	var result repairCommandResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return code, result, out.Bytes()
}

func runRealAcceptanceRepair(t *testing.T, root string, args ...string) (int, repairCommandResult, []byte) {
	t.Helper()
	var out bytes.Buffer
	code := runRepairWithRuntime(args, &out, "", root, loadValidationRuntime)
	if !json.Valid(out.Bytes()) {
		t.Fatalf("invalid repair JSON: %s", out.String())
	}
	var result repairCommandResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return code, result, out.Bytes()
}

func initializeRepairSession(t *testing.T, root string) (string, string) {
	t.Helper()
	specPath := writeGenerateSpec(t, vpcSubnetSpec)
	session := filepath.Join(root, "session")
	code, result, out := runAcceptanceRepair(t,
		"init",
		"--expected-spec", specPath,
		"--intent", "The application subnet must belong to the edge VPC.",
		"--out", session,
		"--json",
	)
	if code != 0 || result.Status != repair.StatusReady {
		t.Fatalf("repair init exit %d: %s", code, out)
	}
	return specPath, session
}

func writeRepairCandidate(t *testing.T, resourceName, target, specName string) string {
	t.Helper()
	spec := strings.ReplaceAll(vpcSubnetSpec, `"name": "edge-network"`, `"name": "`+specName+`"`)
	spec = strings.ReplaceAll(spec, `"edge.id"`, `"`+target+`.id"`)
	spec = strings.ReplaceAll(spec, `"name": "application"`, `"name": "`+resourceName+`"`)
	return writeGenerateSpec(t, spec)
}

func readRepairHandoff(t *testing.T, path string) repairSession {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var session repairSession
	if err = json.Unmarshal(data, &session); err != nil {
		t.Fatal(err)
	}
	return session
}

func TestRepairInitHandsOffWhenConfirmedSpecificationCannotGenerate(t *testing.T) {
	root := t.TempDir()
	specPath := writeGenerateSpec(t, `{
  "schema_version": 1,
  "name": "invalid-confirmed-spec",
  "resources": [
    {
      "logical_id": "invalid",
      "type": "hcs_does_not_exist",
      "arguments": {}
    }
  ]
}`)
	sessionPath := filepath.Join(root, "session")

	code, result, out := runAcceptanceRepair(t,
		"init",
		"--expected-spec", specPath,
		"--intent", "This confirmed resource relationship must remain authoritative.",
		"--out", sessionPath,
		"--json",
	)
	if code != 1 || result.Status != repair.StatusHandoff ||
		result.HandoffReason != repair.ReasonExpectedSpecFailed {
		t.Fatalf("repair init exit %d: %s", code, out)
	}
	if result.Handoff != filepath.Join(sessionPath, "handoff.json") {
		t.Fatalf("repair init did not return the handoff path: %s", out)
	}
	handoff := readRepairHandoff(t, result.Handoff)
	if handoff.Status != repair.StatusHandoff ||
		handoff.HandoffReason != repair.ReasonExpectedSpecFailed ||
		handoff.ExpectedValidation.Stage != "generate" {
		t.Fatalf("unexpected confirmed-expectation handoff: %+v", handoff)
	}
	if _, err := os.Stat(filepath.Join(sessionPath, "session.json")); err != nil {
		t.Fatalf("repair init did not persist the handoff session: %v", err)
	}
}

func TestRepairUsesIndependentConfirmedAssertionAndPassesAfterFix(t *testing.T) {
	root := t.TempDir()
	_, sessionPath := initializeRepairSession(t, root)
	broken := writeRepairCandidate(t, "application", "compute", "initial")

	code, first, out := runAcceptanceRepair(t,
		"run",
		"--session", sessionPath,
		"--spec", broken,
		"--json",
	)
	if code != 1 || first.Status != repair.StatusNeedsRepair || first.Round != 1 {
		t.Fatalf("round 1 exit %d: %s", code, out)
	}
	projectTest, err := os.ReadFile(filepath.Join(sessionPath, "round-1", "project", "mock.tftest.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	confirmedTest, err := os.ReadFile(filepath.Join(sessionPath, "confirmed", "mock.tftest.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(projectTest, confirmedTest) {
		t.Fatal("round project did not use the independently confirmed assertion")
	}
	if !bytes.Contains(projectTest, []byte(`hcs_vpc_subnet.application.vpc_id == "mock-edge-id"`)) {
		t.Fatalf("confirmed assertion was not retained:\n%s", projectTest)
	}

	corrected := writeRepairCandidate(t, "application", "edge", "corrected")
	code, second, out := runAcceptanceRepair(t,
		"run",
		"--session", sessionPath,
		"--spec", corrected,
		"--json",
	)
	if code != 0 || second.Status != repair.StatusPassed || second.Round != 2 {
		t.Fatalf("round 2 exit %d: %s", code, out)
	}
	final := readRepairHandoff(t, filepath.Join(sessionPath, "handoff.json"))
	if final.Status != repair.StatusPassed || len(final.Rounds) != 2 {
		t.Fatalf("unexpected handoff: %+v", final)
	}
	for _, round := range final.Rounds {
		if round.Report == "" || round.RunID == "" {
			t.Fatalf("round %d did not retain its validation report identity: %+v", round.Number, round)
		}
		data, err := os.ReadFile(round.Report)
		if err != nil {
			t.Fatalf("round %d validation report is not readable: %v", round.Number, err)
		}
		var persisted report
		if err = json.Unmarshal(data, &persisted); err != nil {
			t.Fatalf("round %d validation report is invalid: %v", round.Number, err)
		}
		if persisted.Report != round.Report || persisted.RunID != round.RunID {
			t.Fatalf(
				"round %d report identity mismatch: handoff=(%q, %q), persisted=(%q, %q)",
				round.Number,
				round.Report,
				round.RunID,
				persisted.Report,
				persisted.RunID,
			)
		}
	}
}

func TestRepairHandsOffOnSecondRepeatedDiagnosticWithoutMeaningfulChange(t *testing.T) {
	root := t.TempDir()
	_, sessionPath := initializeRepairSession(t, root)

	firstSpec := writeRepairCandidate(t, "application", "compute", "first")
	code, _, out := runAcceptanceRepair(t, "run", "--session", sessionPath, "--spec", firstSpec, "--json")
	if code != 1 {
		t.Fatalf("round 1 exit %d: %s", code, out)
	}
	secondSpec := writeRepairCandidate(t, "application", "compute", "cosmetic")
	code, result, out := runAcceptanceRepair(t, "run", "--session", sessionPath, "--spec", secondSpec, "--json")
	if code != 1 {
		t.Fatalf("round 2 exit %d: %s", code, out)
	}
	if result.Status != repair.StatusHandoff ||
		result.HandoffReason != repair.ReasonRepeatedDiagnostic ||
		result.Round != 2 {
		t.Fatalf("unexpected second-round result: %s", out)
	}
	final := readRepairHandoff(t, filepath.Join(sessionPath, "handoff.json"))
	if final.Status != repair.StatusHandoff ||
		final.HandoffReason != repair.ReasonRepeatedDiagnostic ||
		len(final.Rounds) != 2 {
		t.Fatalf("unexpected handoff: %+v", final)
	}
}

func TestRepairHandsOffAfterThirdMeaningfulFailure(t *testing.T) {
	root := t.TempDir()
	_, sessionPath := initializeRepairSession(t, root)

	for round, name := range []string{"attempt-one", "attempt-two", "attempt-three"} {
		specPath := writeRepairCandidate(t, name, "compute", "spec-"+name)
		code, result, out := runAcceptanceRepair(t, "run", "--session", sessionPath, "--spec", specPath, "--json")
		if round < 2 {
			if code != 1 || result.Status != repair.StatusNeedsRepair {
				t.Fatalf("round %d exit %d: %s", round+1, code, out)
			}
			continue
		}
		if code != 1 || result.Status != repair.StatusHandoff || result.HandoffReason != repair.ReasonRoundLimit {
			t.Fatalf("round 3 exit %d: %s", code, out)
		}
	}
	final := readRepairHandoff(t, filepath.Join(sessionPath, "handoff.json"))
	if final.Status != repair.StatusHandoff ||
		final.HandoffReason != repair.ReasonRoundLimit ||
		len(final.Rounds) != 3 {
		t.Fatalf("unexpected handoff: %+v", final)
	}
}

func TestRepairRejectsChangedConfirmedAssertion(t *testing.T) {
	root := t.TempDir()
	_, sessionPath := initializeRepairSession(t, root)
	assertionPath := filepath.Join(sessionPath, "confirmed", "mock.tftest.hcl")
	data, err := os.ReadFile(assertionPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(assertionPath, append(data, []byte("\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	candidate := writeRepairCandidate(t, "application", "compute", "tamper")
	code, result, out := runAcceptanceRepair(t,
		"run",
		"--session", sessionPath,
		"--spec", candidate,
		"--json",
	)
	if code != 2 || result.Stage != "workspace" ||
		!strings.Contains(result.Detail, "confirmed assertion changed") {
		t.Fatalf("tampered assertion accepted: exit %d: %s", code, out)
	}
	if _, err = os.Stat(filepath.Join(sessionPath, "round-1")); !os.IsNotExist(err) {
		t.Fatalf("tampered assertion created a repair round: %v", err)
	}
}

func TestRepairWithRealTerraformUsesConfirmedAssertion(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	specPath := writeGenerateSpec(t, vpcSubnetSpec)
	sessionPath := filepath.Join(t.TempDir(), "session")
	code, result, out := runRealAcceptanceRepair(t,
		root,
		"init",
		"--expected-spec", specPath,
		"--intent", "The application subnet must belong to the edge VPC.",
		"--out", sessionPath,
		"--json",
	)
	if code != 0 || result.Status != repair.StatusReady {
		t.Fatalf("repair init exit %d: %s", code, out)
	}

	broken := writeRepairCandidate(t, "application", "compute", "real-round-1")
	code, result, out = runRealAcceptanceRepair(t,
		root,
		"run",
		"--session", sessionPath,
		"--spec", broken,
		"--json",
	)
	if code != 1 || result.Status != repair.StatusNeedsRepair ||
		result.Validation.Stage != "test" || result.Validation.ExitCode != 1 {
		t.Fatalf("broken round exit %d: %s", code, out)
	}
	if len(result.Validation.Diagnostics) == 0 {
		t.Fatalf("real assertion failure was not preserved: %s", out)
	}

	corrected := writeRepairCandidate(t, "application", "edge", "real-round-2")
	code, result, out = runRealAcceptanceRepair(t,
		root,
		"run",
		"--session", sessionPath,
		"--spec", corrected,
		"--json",
	)
	if code != 0 || result.Status != repair.StatusPassed ||
		result.Validation.Expected != 1 || result.Validation.Passed != 1 {
		t.Fatalf("corrected round exit %d: %s", code, out)
	}
}
