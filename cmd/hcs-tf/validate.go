package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func (r *report) fail(err error, code int) int {
	r.Status = "failed"
	r.Detail = err.Error()
	return code
}

type terraformRuntime interface {
	configure(string) error
	exec(context.Context, string, ...string) ([]byte, []byte, error)
}

func loadValidationRuntime(root string) (terraformRuntime, error) {
	rt, err := loadRuntime(root)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *report) beginStage(name string, command ...string) int {
	r.Stage = name
	r.Stages = append(r.Stages, stageResult{
		Name:      name,
		Status:    "running",
		Command:   command,
		StartedAt: time.Now().UTC(),
	})
	return len(r.Stages) - 1
}

func (r *report) finishStage(index int, stdout, stderr []byte, code int, failure error) {
	stage := &r.Stages[index]
	stage.DurationMS = time.Since(stage.StartedAt).Milliseconds()
	stage.ExitCode = code
	stage.Stdout = string(stdout)
	stage.Stderr = string(stderr)
	stage.Status = "passed"
	if failure != nil || code != 0 {
		stage.Status = "failed"
		if failure != nil {
			stage.Detail = failure.Error()
		}
	}
}

func (r *report) failStage(index int, stdout, stderr []byte, err error, code int) int {
	r.finishStage(index, stdout, stderr, code, err)
	return r.fail(err, code)
}

func terraformEvidence(stdout, stderr []byte) []byte {
	output := make([]byte, 0, len(stdout)+len(stderr)+1)
	output = append(output, stdout...)
	output = append(output, '\n')
	output = append(output, stderr...)
	return output
}

func terraformFailureExitCode(stage string, output []byte, err error) int {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, exec.ErrNotFound) {
		return 2
	}

	errText := ""
	if err != nil {
		errText = err.Error()
	}
	launchFailure := strings.ToLower(errText)
	if !strings.Contains(launchFailure, "exit status") &&
		(strings.Contains(launchFailure, "executable file not found") ||
			strings.Contains(launchFailure, "failed to start") ||
			strings.Contains(launchFailure, "no such file or directory") ||
			strings.Contains(launchFailure, "permission denied")) {
		return 2
	}

	diagnostic := strings.ToLower(string(output) + "\n" + errText)
	if stage == "init" && containsAny(diagnostic, []string{
		"inconsistent dependency lock file",
		"provider dependency changes detected",
		"lock file is read-only",
	}) {
		return 1
	}
	summaries := structuredDiagnosticSummaries(output)
	for _, summary := range summaries {
		if strings.EqualFold(summary, "Test assertion failed") {
			return 1
		}
	}
	for _, summary := range summaries {
		if containsAny(strings.ToLower(summary), providerRuntimeMarkers) {
			return 2
		}
	}
	if stage == "validate" && len(summaries) != 0 {
		return 1
	}
	for _, marker := range providerRuntimeMarkers {
		if strings.Contains(diagnostic, marker) {
			return 2
		}
	}

	switch stage {
	case "fmt", "init", "validate", "test":
		return 1
	default:
		return 2
	}
}

var providerRuntimeMarkers = []string{
	"failed to load plugin schemas",
	"failed to retrieve schema from provider",
	"plugin did not respond",
	"plugin encountered an error",
	"provider process",
	"error while launching plugin",
	"provider server",
}

func containsAny(text string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func structuredDiagnosticSummaries(data []byte) []string {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var summaries []string
	for {
		var event struct {
			Diagnostics []struct {
				Summary string `json:"summary"`
			} `json:"diagnostics"`
			Diagnostic struct {
				Summary string `json:"summary"`
			} `json:"diagnostic"`
		}
		if err := decoder.Decode(&event); err != nil {
			break
		}
		for _, diagnostic := range event.Diagnostics {
			if diagnostic.Summary != "" {
				summaries = append(summaries, diagnostic.Summary)
			}
		}
		if event.Diagnostic.Summary != "" {
			summaries = append(summaries, event.Diagnostic.Summary)
		}
	}
	return summaries
}

func validateProject(root, project, output string, r *report) (code int) {
	return validateProjectWithRuntime(root, project, output, r, loadValidationRuntime)
}

func validateProjectWithRuntime(
	root, project, output string,
	r *report,
	loadRuntime func(string) (terraformRuntime, error),
) (code int) {
	dir, err := initializeValidationRun(output, r)
	if err != nil {
		return r.fail(err, 2)
	}
	defer func() {
		if err := persistValidationReport(r); err != nil {
			code = r.fail(err, 2)
		}
	}()

	r.Stage = "workspace"
	workspace := r.beginStage("workspace")
	r.finishStage(workspace, nil, nil, 0, nil)

	preflight := r.beginStage("preflight")
	work, err := os.MkdirTemp("", "hcs-project-")
	if err != nil {
		return r.failStage(preflight, nil, nil, err, 2)
	}
	defer os.RemoveAll(work)
	r.Expected, err = prepareProject(project, work)
	if err != nil {
		return r.failStage(preflight, nil, nil, err, 1)
	}
	if err = stageProviderLock(root, project, work); err != nil {
		code := 1
		if errors.Is(err, errPackageProviderLock) {
			code = 2
		}
		return r.failStage(preflight, nil, nil, err, code)
	}
	r.finishStage(preflight, nil, nil, 0, nil)

	integrity := r.beginStage("integrity")
	rt, err := loadRuntime(root)
	if err != nil {
		return r.failStage(integrity, nil, nil, err, 2)
	}
	if err = rt.configure(work); err != nil {
		return r.failStage(integrity, nil, nil, err, 2)
	}
	r.finishStage(integrity, nil, nil, 0, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	stages := [][]string{
		{"fmt", "-check", "-recursive", "-diff", "-no-color"},
		{"init", "-backend=false", "-input=false", "-lockfile=readonly", "-no-color"},
		{"validate", "-json"},
		{"test", "-json", "-no-color"},
	}
	for _, args := range stages {
		stage := r.beginStage(args[0], args...)
		stdout, stderr, execErr := rt.exec(ctx, work, args...)
		outputFile := filepath.Join(dir, args[0]+".out")
		stderrFile := filepath.Join(dir, args[0]+".stderr")
		r.Stages[stage].OutputFile = outputFile
		r.Stages[stage].StderrFile = stderrFile
		if err = os.WriteFile(outputFile, stdout, 0600); err != nil {
			return r.failStage(stage, stdout, stderr, err, 2)
		}
		if err = os.WriteFile(stderrFile, stderr, 0600); err != nil {
			return r.failStage(stage, stdout, stderr, err, 2)
		}
		if ctx.Err() != nil {
			failure := ctx.Err()
			if execErr != nil {
				failure = execErr
			}
			return r.failStage(stage, stdout, stderr, failure, 2)
		}
		evidence := terraformEvidence(stdout, stderr)
		switch args[0] {
		case "validate":
			var v struct {
				Valid       bool
				Diagnostics []json.RawMessage
			}
			if err = json.Unmarshal(stdout, &v); err != nil {
				failure := err
				failureCode := 2
				if execErr != nil {
					failure = execErr
					failureCode = terraformFailureExitCode(args[0], evidence, execErr)
				}
				return r.failStage(stage, stdout, stderr, failure, failureCode)
			}
			r.Diagnostics = v.Diagnostics
			r.Stages[stage].Diagnostics = v.Diagnostics
			if !v.Valid {
				failure := execErr
				if failure == nil {
					failure = fmt.Errorf("Terraform validation failed")
				}
				return r.failStage(stage, stdout, stderr, failure, terraformFailureExitCode(args[0], evidence, execErr))
			}
		case "test":
			diagnosticsBefore := len(r.Diagnostics)
			if err = readTestEvents(stdout, r); err != nil {
				r.Stages[stage].Diagnostics = append([]json.RawMessage(nil), r.Diagnostics[diagnosticsBefore:]...)
				if execErr != nil {
					return r.failStage(stage, stdout, stderr, execErr, terraformFailureExitCode(args[0], evidence, execErr))
				}
				return r.failStage(stage, stdout, stderr, err, 1)
			}
			r.Stages[stage].Diagnostics = append([]json.RawMessage(nil), r.Diagnostics[diagnosticsBefore:]...)
		}
		if execErr != nil {
			return r.failStage(stage, stdout, stderr, execErr, terraformFailureExitCode(args[0], evidence, execErr))
		}
		r.finishStage(stage, stdout, stderr, 0, nil)
	}
	r.Status = "passed"
	return 0
}

func initializeValidationRun(output string, r *report) (string, error) {
	if err := initializeValidationReport(r); err != nil {
		return "", err
	}
	if output == "" {
		output = os.TempDir()
	}
	output, err := filepath.Abs(output)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(output, 0700); err != nil {
		return "", err
	}
	if r.Report != "" {
		return filepath.Dir(r.Report), nil
	}
	dir, err := os.MkdirTemp(output, "hcs-run-"+r.RunID+"-")
	if err != nil {
		return "", err
	}
	r.Report = filepath.Join(dir, "report.json")
	return dir, nil
}

func persistValidationReport(r *report) error {
	if r.Report == "" {
		return errors.New("validation report path is not initialized")
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.Report, data, 0600)
}
func readTestEvents(data []byte, r *report) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	summaries := 0
	for {
		var event struct {
			Type       string
			Diagnostic json.RawMessage
			Summary    struct {
				Status                           string
				Passed, Failed, Errored, Skipped int
			} `json:"test_summary"`
		}
		err := dec.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if event.Type == "diagnostic" {
			r.Diagnostics = append(r.Diagnostics, event.Diagnostic)
		}
		if event.Type == "test_summary" {
			summaries++
			r.Passed = event.Summary.Passed
			if event.Summary.Status != "pass" || event.Summary.Failed+event.Summary.Errored+event.Summary.Skipped != 0 {
				return fmt.Errorf("mock plans did not all pass")
			}
		}
	}
	if summaries != 1 || r.Passed != r.Expected {
		return fmt.Errorf("expected %d passing mock plans, observed %d", r.Expected, r.Passed)
	}
	return nil
}
