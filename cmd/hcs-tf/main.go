package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"hcs-tf/internal/catalog"
)

type stageResult struct {
	Name        string            `json:"name"`
	Status      string            `json:"status"`
	Command     []string          `json:"command,omitempty"`
	StartedAt   time.Time         `json:"started_at"`
	DurationMS  int64             `json:"duration_ms"`
	ExitCode    int               `json:"exit_code"`
	Stdout      string            `json:"stdout,omitempty"`
	Stderr      string            `json:"stderr,omitempty"`
	OutputFile  string            `json:"output_file,omitempty"`
	StderrFile  string            `json:"stderr_file,omitempty"`
	Detail      string            `json:"detail,omitempty"`
	Diagnostics []json.RawMessage `json:"diagnostics,omitempty"`
}

type report struct {
	Report           string            `json:"report,omitempty"`
	Expected         int               `json:"expected,omitempty"`
	Passed           int               `json:"passed"`
	Diagnostics      []json.RawMessage `json:"diagnostics,omitempty"`
	SchemaVersion    int               `json:"schema_version"`
	RunID            string            `json:"run_id,omitempty"`
	CLIVersion       string            `json:"cli_version,omitempty"`
	TerraformVersion string            `json:"terraform_version,omitempty"`
	Provider         string            `json:"provider,omitempty"`
	ProviderVersion  string            `json:"provider_version,omitempty"`
	Platform         string            `json:"platform,omitempty"`
	Status           string            `json:"status"`
	Stage            string            `json:"stage"`
	Detail           string            `json:"detail,omitempty"`
	Stages           []stageResult     `json:"stages,omitempty"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdout)) }

func newRunID() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("generate run ID: %w", err)
	}
	return hex.EncodeToString(random[:]), nil
}

func initializeValidationReport(r *report) error {
	if r.RunID == "" {
		runID, err := newRunID()
		if err != nil {
			return err
		}
		r.RunID = runID
	}
	r.CLIVersion = Version
	r.TerraformVersion = "1.17.1"
	r.Provider = address
	r.ProviderVersion = catalog.Version
	r.Platform = runtime.GOOS + "_" + runtime.GOARCH
	return nil
}

func run(args []string, out io.Writer) int {
	return runWithExecutable(args, out, "")
}

func runWithExecutable(args []string, out io.Writer, executable string) int {
	if len(args) > 0 && args[0] == "inputs" {
		return runInputs(args[1:], out)
	}
	if len(args) > 0 && args[0] == "catalog" {
		return runCatalogWithExecutable(args[1:], out, executable)
	}
	if len(args) > 0 && args[0] == "generate" {
		return runGenerateWithExecutable(args[1:], out, executable)
	}
	if len(args) > 0 && args[0] == "repair" {
		return runRepairWithExecutable(args[1:], out, executable)
	}
	if len(args) > 0 && args[0] == "version" {
		return runVersion(args[1:], out)
	}
	result := report{SchemaVersion: 1, Status: "failed", Stage: "usage"}
	defer func() { json.NewEncoder(out).Encode(result) }()
	if len(args) == 0 || (args[0] != "doctor" && args[0] != "validate") {
		result.Detail = "expected doctor, validate, generate, repair, catalog, inputs or version"
		return 2
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("bundle", "", "package directory containing bundle and manifests")
	flags.Bool("json", true, "emit JSON")
	var project, output string
	if args[0] == "validate" {
		flags.StringVar(&project, "project", "", "input module")
		flags.StringVar(&output, "out", "", "parent for per-run reports (default: system temp)")
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		result.Detail = "invalid command arguments"
		return 2
	}
	validateCommand := args[0] == "validate"
	if validateCommand {
		if project == "" {
			result.Detail = "--project is required"
			return 2
		}
		if _, err := initializeValidationRun(output, &result); err != nil {
			result.Stage = "workspace"
			result.Detail = err.Error()
			return 2
		}
	}
	bundleRoot, err := resolveBundleRoot(executable, *root)
	if err != nil {
		result.Stage = "workspace"
		result.Detail = err.Error()
		if validateCommand {
			stage := result.beginStage("workspace")
			result.finishStage(stage, nil, nil, 2, err)
			result.Status = "failed"
			if reportErr := persistValidationReport(&result); reportErr != nil {
				result.Detail = reportErr.Error()
			}
		}
		return 2
	}
	if validateCommand {
		return validateProject(bundleRoot, project, output, &result)
	}
	result.Stage = "integrity"
	rt, err := loadRuntime(bundleRoot)
	if err != nil {
		result.Detail = err.Error()
		return 2
	}
	work, err := os.MkdirTemp("", "hcs-tf-")
	if err != nil {
		result.Detail = err.Error()
		return 2
	}
	defer os.RemoveAll(work)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	result.Stage = "init"
	if err := rt.configure(work); err != nil {
		result.Detail = err.Error()
		return 2
	}
	if err := os.WriteFile(filepath.Join(work, "main.tf"), []byte(providerConfig), 0600); err != nil {
		result.Detail = err.Error()
		return 2
	}
	if _, _, err := rt.exec(ctx, work, "init", "-backend=false", "-input=false", "-no-color"); err != nil {
		result.Detail = err.Error()
		return 2
	}
	result.Stage = "schema"
	raw, _, err := rt.exec(ctx, work, "providers", "schema", "-json")
	if err != nil {
		result.Detail = err.Error()
		return 2
	}
	var schema struct {
		Providers map[string]json.RawMessage `json:"provider_schemas"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil || schema.Providers[address] == nil {
		result.Detail = fmt.Sprintf("missing schema for %s", address)
		return 2
	}
	result.Status = "passed"
	return 0
}
