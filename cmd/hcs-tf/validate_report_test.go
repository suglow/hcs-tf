package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

type persistedStage struct {
	Name        string            `json:"name"`
	Status      string            `json:"status"`
	ExitCode    int               `json:"exit_code"`
	Stdout      string            `json:"stdout,omitempty"`
	Stderr      string            `json:"stderr,omitempty"`
	OutputFile  string            `json:"output_file,omitempty"`
	StderrFile  string            `json:"stderr_file,omitempty"`
	Detail      string            `json:"detail,omitempty"`
	Diagnostics []json.RawMessage `json:"diagnostics,omitempty"`
}

type persistedValidationReport struct {
	SchemaVersion    int               `json:"schema_version"`
	RunID            string            `json:"run_id"`
	CLIVersion       string            `json:"cli_version"`
	TerraformVersion string            `json:"terraform_version"`
	Provider         string            `json:"provider"`
	ProviderVersion  string            `json:"provider_version"`
	Platform         string            `json:"platform"`
	Report           string            `json:"report"`
	Status           string            `json:"status"`
	Stage            string            `json:"stage"`
	Detail           string            `json:"detail,omitempty"`
	Expected         int               `json:"expected,omitempty"`
	Passed           int               `json:"passed"`
	Diagnostics      []json.RawMessage `json:"diagnostics,omitempty"`
	Stages           []persistedStage  `json:"stages"`
}

type reportContractRuntime struct {
	validateStdout []byte
	validateStderr []byte
	validateErr    error
	testStdout     []byte
	testStderr     []byte
	testErr        error
}

func (f reportContractRuntime) configure(string) error {
	return nil
}

func (f reportContractRuntime) exec(_ context.Context, _ string, args ...string) ([]byte, []byte, error) {
	switch args[0] {
	case "fmt", "init":
		return nil, nil, nil
	case "validate":
		return f.validateStdout, f.validateStderr, f.validateErr
	case "test":
		return f.testStdout, f.testStderr, f.testErr
	default:
		return nil, nil, errors.New("unexpected Terraform stage " + args[0])
	}
}

func writeReportProject(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	test := `mock_provider "hcs" {}

run "contract" {
  command = plan
}
`
	for name, data := range map[string]string{
		"main.tf":             providerConfig,
		"mock.tftest.hcl":     test,
		".terraform.lock.hcl": "# supplied by the project\n",
	} {
		if err := os.WriteFile(filepath.Join(project, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func readPersistedValidationReport(t *testing.T, path string) persistedValidationReport {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var result persistedValidationReport
	if err = json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func assertReportMetadata(t *testing.T, result persistedValidationReport) {
	t.Helper()
	if result.SchemaVersion != 1 || result.RunID == "" || result.CLIVersion == "" ||
		result.TerraformVersion != "1.17.1" || result.Provider != address ||
		result.ProviderVersion != "2.4.29" || result.Platform != runtime.GOOS+"_"+runtime.GOARCH {
		t.Fatalf("incomplete report metadata: %+v", result)
	}
}

func stageNames(result persistedValidationReport) string {
	names := make([]string, 0, len(result.Stages))
	for _, stage := range result.Stages {
		names = append(names, stage.Name+":"+stage.Status)
	}
	return strings.Join(names, ",")
}

func assertDiagnosticEvidence(t *testing.T, raw json.RawMessage, address string, line int) {
	t.Helper()
	var diagnostic struct {
		Address string `json:"address"`
		Range   struct {
			Filename string `json:"filename"`
			Start    struct {
				Line int `json:"line"`
			} `json:"start"`
		} `json:"range"`
	}
	if err := json.Unmarshal(raw, &diagnostic); err != nil {
		t.Fatal(err)
	}
	if diagnostic.Address != address || diagnostic.Range.Filename != "main.tf" || diagnostic.Range.Start.Line != line {
		t.Fatalf("diagnostic evidence was not preserved: %s", raw)
	}
}

func reportRuntimeLoader(r reportContractRuntime) func(string) (terraformRuntime, error) {
	return func(string) (terraformRuntime, error) {
		return r, nil
	}
}

func TestValidationReportPersistsSuccessfulStageHistory(t *testing.T) {
	project := writeReportProject(t)
	output := t.TempDir()
	result := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	code := validateProjectWithRuntime(
		"unused",
		project,
		output,
		&result,
		reportRuntimeLoader(reportContractRuntime{
			validateStdout: []byte(`{"valid":true,"error_count":0,"warning_count":0}`),
			testStdout:     []byte(`{"@level":"info","type":"test_summary","test_summary":{"status":"pass","passed":1,"failed":0,"errored":0,"skipped":0}}`),
		}),
	)
	if code != 0 {
		t.Fatalf("exit %d: %+v", code, result)
	}

	persisted := readPersistedValidationReport(t, result.Report)
	assertReportMetadata(t, persisted)
	if persisted.Status != "passed" || persisted.Stage != "test" || persisted.Passed != 1 {
		t.Fatalf("unexpected result: %+v", persisted)
	}
	if got := stageNames(persisted); got != "workspace:passed,preflight:passed,integrity:passed,fmt:passed,init:passed,validate:passed,test:passed" {
		t.Fatalf("stage history %q", got)
	}
	validateStage := persisted.Stages[5]
	if validateStage.OutputFile == "" || validateStage.Stdout == "" {
		t.Fatalf("validate output was not preserved: %+v", validateStage)
	}
	data, err := os.ReadFile(validateStage.OutputFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != validateStage.Stdout {
		t.Fatal("persisted validate output differs from the stage file")
	}
}

func TestValidationReportPersistsPackageLocationFailure(t *testing.T) {
	project := writeReportProject(t)
	output := t.TempDir()
	packageRoot := filepath.Join(t.TempDir(), "缺少 清单")
	executable := packagedExecutable(packageRoot)
	var reported bytes.Buffer
	code := runWithExecutable([]string{
		"validate",
		"--project", project,
		"--out", output,
		"--json",
	}, &reported, executable)
	if code != 2 {
		t.Fatalf("exit %d: %s", code, reported.String())
	}
	var result report
	if err := json.Unmarshal(reported.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.RunID == "" || result.CLIVersion == "" || result.Platform == "" {
		t.Fatalf("package location failure lost run metadata: %s", reported.String())
	}
	if result.Report == "" {
		t.Fatalf("package location failure has no report path: %s", reported.String())
	}
	persisted := readPersistedValidationReport(t, result.Report)
	assertReportMetadata(t, persisted)
	if persisted.Stage != "workspace" || len(persisted.Stages) != 1 ||
		persisted.Stages[0].Name != "workspace" || persisted.Stages[0].Status != "failed" ||
		persisted.Stages[0].ExitCode != 2 {
		t.Fatalf("package location failure stages: %+v", persisted)
	}
}

func TestValidationReportPersistsPreflightFailure(t *testing.T) {
	project := writeReportProject(t)
	if err := os.Remove(filepath.Join(project, "mock.tftest.hcl")); err != nil {
		t.Fatal(err)
	}
	result := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	code := validateProjectWithRuntime(
		"unused",
		project,
		t.TempDir(),
		&result,
		reportRuntimeLoader(reportContractRuntime{}),
	)
	if code != 1 {
		t.Fatalf("exit %d: %+v", code, result)
	}
	persisted := readPersistedValidationReport(t, result.Report)
	assertReportMetadata(t, persisted)
	got := stageNames(persisted)
	if persisted.Stage != "preflight" || got != "workspace:passed,preflight:failed" {
		t.Fatalf("stage history %q", got)
	}
	if persisted.Detail == "" || persisted.Stages[1].Detail != persisted.Detail {
		t.Fatalf("preflight failure was not preserved: %+v", persisted)
	}
}

func TestValidationTreatsInvalidPackageProviderLockAsRuntimeFailure(t *testing.T) {
	tests := []struct {
		name, contents string
	}{
		{name: "missing"},
		{name: "invalid", contents: "provider \"registry.terraform.io/huaweicloud/hcs\" {}\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			project := writeReportProject(t)
			if err := os.Remove(filepath.Join(project, ".terraform.lock.hcl")); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			manifestDir := filepath.Join(root, "manifests")
			if err := os.MkdirAll(manifestDir, 0700); err != nil {
				t.Fatal(err)
			}
			if tc.contents != "" {
				if err := os.WriteFile(filepath.Join(manifestDir, "provider-lock.hcl"), []byte(tc.contents), 0600); err != nil {
					t.Fatal(err)
				}
			}

			result := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
			code := validateProjectWithRuntime(
				root,
				project,
				t.TempDir(),
				&result,
				reportRuntimeLoader(reportContractRuntime{}),
			)
			if code != 2 {
				t.Fatalf("exit %d, want package runtime failure: %+v", code, result)
			}
			persisted := readPersistedValidationReport(t, result.Report)
			if persisted.Status != "failed" || !strings.Contains(persisted.Detail, "provider lock") {
				t.Fatalf("package lock failure was not preserved: %+v", persisted)
			}
		})
	}
}

func TestValidationReportPersistsProviderFailure(t *testing.T) {
	project := writeReportProject(t)
	diagnostic := `{"severity":"error","summary":"Failed to load plugin schemas","detail":"Plugin did not respond","range":{"filename":"main.tf","start":{"line":3,"column":1}},"address":"hcs_vpc.example"}`
	stdout := []byte(`{"valid":false,"error_count":1,"warning_count":0,"diagnostics":[` + diagnostic + `]}`)
	stderr := []byte("Failed to load plugin schemas: Plugin did not respond\n")
	result := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	code := validateProjectWithRuntime(
		"unused",
		project,
		t.TempDir(),
		&result,
		reportRuntimeLoader(reportContractRuntime{
			validateStdout: stdout,
			validateStderr: stderr,
			validateErr:    errors.New("exit status 1"),
		}),
	)
	if code != 2 {
		t.Fatalf("exit %d: %+v", code, result)
	}
	persisted := readPersistedValidationReport(t, result.Report)
	assertReportMetadata(t, persisted)
	got := stageNames(persisted)
	if persisted.Stage != "validate" || got != "workspace:passed,preflight:passed,integrity:passed,fmt:passed,init:passed,validate:failed" {
		t.Fatalf("stage history %q", got)
	}
	stage := persisted.Stages[len(persisted.Stages)-1]
	if stage.ExitCode != 2 || stage.Stdout != string(stdout) || stage.Stderr != string(stderr) ||
		stage.OutputFile == "" || stage.StderrFile == "" || len(stage.Diagnostics) != 1 {
		t.Fatalf("provider evidence was not preserved: %+v", stage)
	}
	assertDiagnosticEvidence(t, persisted.Diagnostics[0], "hcs_vpc.example", 3)
}

func TestValidationReportPersistsAssertionFailure(t *testing.T) {
	project := writeReportProject(t)
	diagnostic := `{"severity":"error","summary":"Test assertion failed","detail":"security group ID did not match","range":{"filename":"main.tf","start":{"line":9,"column":3}},"address":"hcs_security_group.edge"}`
	stdout := []byte(
		`{"@level":"info","type":"diagnostic","diagnostic":` + diagnostic + "}\n" +
			`{"@level":"info","type":"test_summary","test_summary":{"status":"fail","passed":0,"failed":1,"errored":0,"skipped":0}}`,
	)
	result := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	code := validateProjectWithRuntime(
		"unused",
		project,
		t.TempDir(),
		&result,
		reportRuntimeLoader(reportContractRuntime{
			validateStdout: []byte(`{"valid":true,"error_count":0,"warning_count":0}`),
			testStdout:     stdout,
			testErr:        errors.New("exit status 1"),
		}),
	)
	if code != 1 {
		t.Fatalf("exit %d: %+v", code, result)
	}
	persisted := readPersistedValidationReport(t, result.Report)
	assertReportMetadata(t, persisted)
	got := stageNames(persisted)
	if persisted.Stage != "test" || got != "workspace:passed,preflight:passed,integrity:passed,fmt:passed,init:passed,validate:passed,test:failed" {
		t.Fatalf("stage history %q", got)
	}
	stage := persisted.Stages[len(persisted.Stages)-1]
	if stage.ExitCode != 1 || len(stage.Diagnostics) != 1 {
		t.Fatalf("assertion evidence was not preserved: %+v", stage)
	}
	assertDiagnosticEvidence(t, stage.Diagnostics[0], "hcs_security_group.edge", 9)
}

func TestValidationReportsUseDistinctRunDirectoriesConcurrently(t *testing.T) {
	output := t.TempDir()
	projects := []string{writeReportProject(t), writeReportProject(t)}
	results := make([]report, 2)
	var wg sync.WaitGroup
	failures := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			results[index] = report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
			code := validateProjectWithRuntime(
				"unused",
				projects[index],
				output,
				&results[index],
				reportRuntimeLoader(reportContractRuntime{
					validateStdout: []byte(`{"valid":true,"error_count":0,"warning_count":0}`),
					testStdout:     []byte(`{"type":"test_summary","test_summary":{"status":"pass","passed":1,"failed":0,"errored":0,"skipped":0}}`),
				}),
			)
			if code != 0 {
				failures[index] = errors.New("concurrent validation failed")
			}
		}(i)
	}
	wg.Wait()
	for _, err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	if results[0].RunID == "" || results[1].RunID == "" || results[0].RunID == results[1].RunID ||
		results[0].Report == results[1].Report {
		t.Fatalf("run identity was not isolated: %+v", results)
	}
}
