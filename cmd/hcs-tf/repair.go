package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"hcs-tf/internal/catalog"
	"hcs-tf/internal/generate"
	"hcs-tf/internal/repair"
)

type repairSession struct {
	SchemaVersion            int               `json:"schema_version"`
	Intent                   string            `json:"intent"`
	ConfirmedSpec            string            `json:"confirmed_spec"`
	ConfirmedSpecSHA256      string            `json:"confirmed_spec_sha256"`
	ConfirmedProject         string            `json:"confirmed_project"`
	ConfirmedAssertion       string            `json:"confirmed_assertion"`
	ConfirmedAssertionSHA256 string            `json:"confirmed_assertion_sha256"`
	ExpectedGeneration       generate.Report   `json:"expected_generation"`
	ExpectedValidation       repair.Validation `json:"expected_validation"`
	Status                   string            `json:"status"`
	HandoffReason            string            `json:"handoff_reason,omitempty"`
	Rounds                   []repairRound     `json:"rounds"`
}

type repairRound struct {
	Number                int               `json:"round"`
	Spec                  string            `json:"spec"`
	SpecSHA256            string            `json:"spec_sha256"`
	SemanticFingerprint   string            `json:"semantic_fingerprint"`
	MeaningfulChange      bool              `json:"meaningful_change"`
	ConfirmedAssertionSHA string            `json:"confirmed_assertion_sha256"`
	Project               string            `json:"project"`
	Generation            generate.Report   `json:"generation"`
	Report                string            `json:"report"`
	RunID                 string            `json:"run_id"`
	Validation            repair.Validation `json:"validation"`
	DiagnosticFingerprint string            `json:"diagnostic_fingerprint,omitempty"`
}

type repairCommandResult struct {
	SchemaVersion      int               `json:"schema_version"`
	Status             string            `json:"status"`
	HandoffReason      string            `json:"handoff_reason,omitempty"`
	Stage              string            `json:"stage,omitempty"`
	Detail             string            `json:"detail,omitempty"`
	Session            string            `json:"session,omitempty"`
	Handoff            string            `json:"handoff,omitempty"`
	Round              int               `json:"round,omitempty"`
	Project            string            `json:"project,omitempty"`
	Spec               string            `json:"spec,omitempty"`
	ConfirmedSpec      string            `json:"confirmed_spec,omitempty"`
	ConfirmedAssertion string            `json:"confirmed_assertion,omitempty"`
	Validation         repair.Validation `json:"validation"`
}

func runRepair(args []string, out io.Writer) int {
	return runRepairWithExecutable(args, out, "")
}

func runRepairWithExecutable(args []string, out io.Writer, executable string) int {
	return runRepairWithRuntime(args, out, executable, "", loadValidationRuntime)
}

func runRepairWithRuntime(
	args []string,
	out io.Writer,
	executable string,
	rootOverride string,
	loadRuntime func(string) (terraformRuntime, error),
) int {
	if len(args) == 0 || (args[0] != "init" && args[0] != "run") {
		return writeRepairFailure(out, "usage", errors.New("expected repair init or repair run"), 2)
	}
	flags := flag.NewFlagSet("repair "+args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	bundle := flags.String("bundle", "", "package directory containing bundle and manifests")
	flags.Bool("json", true, "emit JSON")
	switch args[0] {
	case "init":
		expectedSpec := flags.String("expected-spec", "", "confirmed specification that defines independent acceptance assertions")
		intent := flags.String("intent", "", "user-confirmed relationship or expected outcome")
		output := flags.String("out", "", "new repair session directory")
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
			return writeRepairFailure(out, "usage", errors.New("invalid repair init arguments"), 2)
		}
		if *expectedSpec == "" || *intent == "" || *output == "" {
			return writeRepairFailure(out, "usage", errors.New("repair init requires --expected-spec, --intent and --out"), 2)
		}
		root, err := repairBundleRoot(executable, rootOverride, *bundle)
		if err != nil {
			return writeRepairFailure(out, "workspace", err, 2)
		}
		return repairInit(root, *expectedSpec, *intent, *output, out, loadRuntime)
	case "run":
		sessionPath := flags.String("session", "", "repair session directory")
		specPath := flags.String("spec", "", "candidate specification for this round")
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
			return writeRepairFailure(out, "usage", errors.New("invalid repair run arguments"), 2)
		}
		if *sessionPath == "" || *specPath == "" {
			return writeRepairFailure(out, "usage", errors.New("repair run requires --session and --spec"), 2)
		}
		root, err := repairBundleRoot(executable, rootOverride, *bundle)
		if err != nil {
			return writeRepairFailure(out, "workspace", err, 2)
		}
		return repairRun(root, *sessionPath, *specPath, out, loadRuntime)
	default:
		return writeRepairFailure(out, "usage", errors.New("unsupported repair command"), 2)
	}
}

func repairBundleRoot(executable, override, explicit string) (string, error) {
	if override != "" {
		return filepath.Abs(override)
	}
	return resolveBundleRoot(executable, explicit)
}

func repairInit(
	root, expectedSpecPath, intent, output string,
	out io.Writer,
	loadRuntime func(string) (terraformRuntime, error),
) int {
	output, err := filepath.Abs(output)
	if err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	if _, err := os.Lstat(output); err == nil {
		return writeRepairFailure(out, "workspace", fmt.Errorf("repair session already exists: %s", output), 2)
	} else if !errors.Is(err, os.ErrNotExist) {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	if err = os.MkdirAll(output, 0700); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}

	specData, err := os.ReadFile(expectedSpecPath)
	if err != nil {
		return writeRepairFailure(out, "spec", err, 2)
	}
	spec, err := generate.Decode(bytes.NewReader(specData))
	if err != nil {
		return writeRepairFailure(out, "spec", err, 1)
	}
	c, err := catalog.Load(root)
	if err != nil {
		return writeRepairFailure(out, "catalog", err, 2)
	}
	providerLock, err := readProviderLock(root)
	if err != nil {
		return writeRepairFailure(out, "catalog", err, 2)
	}

	confirmedDir := filepath.Join(output, "confirmed")
	if err = os.MkdirAll(confirmedDir, 0700); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	confirmedSpec := filepath.Join(confirmedDir, "spec.json")
	if err = os.WriteFile(confirmedSpec, specData, 0600); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	confirmedProject := filepath.Join(confirmedDir, "project")
	generation, err := generate.Generate(c, spec, confirmedProject, providerLock)
	if err != nil {
		validation := repair.Validation{
			ExitCode: 1,
			Stage:    "generate",
			Status:   "failed",
			Detail:   err.Error(),
		}
		session := repairSession{
			SchemaVersion:       1,
			Intent:              intent,
			ConfirmedSpec:       confirmedSpec,
			ConfirmedSpecSHA256: dataSHA256(specData),
			ExpectedGeneration:  generation,
			ExpectedValidation:  validation,
			Status:              repair.StatusHandoff,
			HandoffReason:       repair.ReasonExpectedSpecFailed,
			Rounds:              []repairRound{},
		}
		if err = persistRepairSession(output, session); err != nil {
			return writeRepairFailure(out, "workspace", err, 2)
		}
		if err = writeRepairHandoff(output, session); err != nil {
			return writeRepairFailure(out, "workspace", err, 2)
		}
		result := repairCommandResult{
			SchemaVersion: 1,
			Status:        session.Status,
			HandoffReason: session.HandoffReason,
			Stage:         validation.Stage,
			Detail:        validation.Detail,
			Session:       output,
			Handoff:       filepath.Join(output, "handoff.json"),
			ConfirmedSpec: confirmedSpec,
			Validation:    validation,
		}
		_ = json.NewEncoder(out).Encode(result)
		return 1
	}
	confirmedAssertion := filepath.Join(confirmedDir, "mock.tftest.hcl")
	if err = copyFile(filepath.Join(confirmedProject, "mock.tftest.hcl"), confirmedAssertion); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	confirmedAssertionHash, err := fileSHA256(confirmedAssertion)
	if err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}

	validationReport := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	code := validateProjectWithRuntime(
		root,
		confirmedProject,
		filepath.Join(confirmedDir, "runs"),
		&validationReport,
		loadRuntime,
	)
	validation := validationSummary(&validationReport, code)
	session := repairSession{
		SchemaVersion:            1,
		Intent:                   intent,
		ConfirmedSpec:            confirmedSpec,
		ConfirmedSpecSHA256:      dataSHA256(specData),
		ConfirmedProject:         confirmedProject,
		ConfirmedAssertion:       confirmedAssertion,
		ConfirmedAssertionSHA256: confirmedAssertionHash,
		ExpectedGeneration:       generation,
		ExpectedValidation:       validation,
		Status:                   repair.StatusReady,
		Rounds:                   []repairRound{},
	}
	if code != 0 {
		session.Status = repair.StatusHandoff
		session.HandoffReason = repair.ReasonExpectedSpecFailed
		if code == 2 {
			session.HandoffReason = repair.ReasonRuntimeFailure
		}
	}
	if err = persistRepairSession(output, session); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	result := repairCommandResult{
		SchemaVersion:      1,
		Status:             session.Status,
		HandoffReason:      session.HandoffReason,
		Session:            output,
		ConfirmedSpec:      confirmedSpec,
		ConfirmedAssertion: confirmedAssertion,
		Validation:         validation,
	}
	if code != 0 {
		result.Stage = validation.Stage
		result.Detail = validation.Detail
		if err = writeRepairHandoff(output, session); err != nil {
			result.Status = repair.StatusHandoff
			result.HandoffReason = repair.ReasonRuntimeFailure
			result.Detail = err.Error()
			_ = json.NewEncoder(out).Encode(result)
			return 2
		}
		result.Handoff = filepath.Join(output, "handoff.json")
	}
	_ = json.NewEncoder(out).Encode(result)
	return code
}

func repairRun(
	root, sessionPath, specPath string,
	out io.Writer,
	loadRuntime func(string) (terraformRuntime, error),
) int {
	sessionPath, err := filepath.Abs(sessionPath)
	if err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	session, err := loadRepairSession(sessionPath)
	if err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	if session.Status != repair.StatusReady && session.Status != repair.StatusNeedsRepair {
		return writeRepairFailure(out, "workspace", fmt.Errorf("repair session is %s and cannot accept another round", session.Status), 2)
	}
	if len(session.Rounds) >= 3 {
		return writeRepairFailure(out, "workspace", errors.New("repair session reached the maximum of 3 rounds"), 2)
	}
	if err = verifyRepairConfirmation(session); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}

	specData, err := os.ReadFile(specPath)
	if err != nil {
		return writeRepairFailure(out, "spec", err, 2)
	}
	spec, err := generate.Decode(bytes.NewReader(specData))
	if err != nil {
		return writeRepairFailure(out, "spec", err, 1)
	}
	semanticFingerprint, err := repair.SemanticFingerprint(spec)
	if err != nil {
		return writeRepairFailure(out, "spec", err, 1)
	}
	meaningfulChange := len(session.Rounds) != 0 &&
		session.Rounds[len(session.Rounds)-1].SemanticFingerprint != semanticFingerprint

	number := len(session.Rounds) + 1
	roundDir := filepath.Join(sessionPath, fmt.Sprintf("round-%d", number))
	if err = os.Mkdir(roundDir, 0700); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	storedSpec := filepath.Join(roundDir, "spec.json")
	if err = os.WriteFile(storedSpec, specData, 0600); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}

	c, err := catalog.Load(root)
	if err != nil {
		return writeRepairFailure(out, "catalog", err, 2)
	}
	providerLock, err := readProviderLock(root)
	if err != nil {
		return writeRepairFailure(out, "catalog", err, 2)
	}
	project := filepath.Join(roundDir, "project")
	generation, err := generate.Generate(c, spec, project, providerLock)
	if err != nil {
		return writeRepairFailure(out, "generate", err, 1)
	}
	if err = copyFile(session.ConfirmedAssertion, filepath.Join(project, "mock.tftest.hcl")); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}

	validationReport := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	code := validateProjectWithRuntime(
		root,
		project,
		filepath.Join(roundDir, "runs"),
		&validationReport,
		loadRuntime,
	)
	validation := validationSummary(&validationReport, code)
	round := repairRound{
		Number:                number,
		Spec:                  storedSpec,
		SpecSHA256:            dataSHA256(specData),
		SemanticFingerprint:   semanticFingerprint,
		MeaningfulChange:      meaningfulChange,
		ConfirmedAssertionSHA: session.ConfirmedAssertionSHA256,
		Project:               project,
		Generation:            generation,
		Report:                validationReport.Report,
		RunID:                 validationReport.RunID,
		Validation:            validation,
	}
	if code != 0 {
		round.DiagnosticFingerprint = repair.DiagnosticFingerprint(validation.Stage, validation.Diagnostics)
	}
	history := make([]repair.Round, 0, len(session.Rounds))
	for _, previous := range session.Rounds {
		history = append(history, repair.Round{
			Number:                previous.Number,
			MeaningfulChange:      previous.MeaningfulChange,
			SemanticFingerprint:   previous.SemanticFingerprint,
			DiagnosticFingerprint: previous.DiagnosticFingerprint,
			Validation:            previous.Validation,
		})
	}
	decision := repair.Advance(history, repair.Round{
		Number:                round.Number,
		MeaningfulChange:      round.MeaningfulChange,
		SemanticFingerprint:   round.SemanticFingerprint,
		DiagnosticFingerprint: round.DiagnosticFingerprint,
		Validation:            round.Validation,
	})
	session.Rounds = append(session.Rounds, round)
	session.Status = decision.Status
	session.HandoffReason = decision.HandoffReason
	if err = persistRepairSession(sessionPath, session); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	if session.Status == repair.StatusPassed || session.Status == repair.StatusHandoff {
		if err = writeRepairHandoff(sessionPath, session); err != nil {
			return writeRepairFailure(out, "workspace", err, 2)
		}
	}

	result := repairCommandResult{
		SchemaVersion:      1,
		Status:             session.Status,
		HandoffReason:      session.HandoffReason,
		Session:            sessionPath,
		Round:              number,
		Project:            project,
		Spec:               storedSpec,
		ConfirmedSpec:      session.ConfirmedSpec,
		ConfirmedAssertion: session.ConfirmedAssertion,
		Validation:         validation,
	}
	if session.Status == repair.StatusPassed || session.Status == repair.StatusHandoff {
		result.Handoff = filepath.Join(sessionPath, "handoff.json")
	}
	if code != 0 {
		result.Stage = validation.Stage
		result.Detail = validation.Detail
	}
	_ = json.NewEncoder(out).Encode(result)
	return code
}

func validationSummary(validationReport *report, code int) repair.Validation {
	return repair.Validation{
		ExitCode:    code,
		Stage:       validationReport.Stage,
		Status:      validationReport.Status,
		Detail:      validationReport.Detail,
		Expected:    validationReport.Expected,
		Passed:      validationReport.Passed,
		Diagnostics: append([]json.RawMessage(nil), validationReport.Diagnostics...),
	}
}

func verifyRepairConfirmation(session repairSession) error {
	specHash, err := fileSHA256(session.ConfirmedSpec)
	if err != nil {
		return fmt.Errorf("read confirmed specification: %w", err)
	}
	if specHash != session.ConfirmedSpecSHA256 {
		return errors.New("confirmed specification changed during the repair session")
	}
	assertionHash, err := fileSHA256(session.ConfirmedAssertion)
	if err != nil {
		return fmt.Errorf("read confirmed assertion: %w", err)
	}
	if assertionHash != session.ConfirmedAssertionSHA256 {
		return errors.New("confirmed assertion changed during the repair session")
	}
	return nil
}

func persistRepairSession(sessionPath string, session repairSession) error {
	return writeJSONFile(filepath.Join(sessionPath, "session.json"), session)
}

func writeRepairHandoff(sessionPath string, session repairSession) error {
	return writeJSONFile(filepath.Join(sessionPath, "handoff.json"), session)
}

func loadRepairSession(sessionPath string) (repairSession, error) {
	var session repairSession
	data, err := os.ReadFile(filepath.Join(sessionPath, "session.json"))
	if err != nil {
		return session, err
	}
	if err = json.Unmarshal(data, &session); err != nil {
		return session, fmt.Errorf("invalid repair session: %w", err)
	}
	if session.SchemaVersion != 1 {
		return session, fmt.Errorf("unsupported repair session schema_version %d", session.SchemaVersion)
	}
	return session, nil
}

func writeJSONFile(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0600)
}

func copyFile(source, destination string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(destination, data, 0600)
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return dataSHA256(data), nil
}

func dataSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func writeRepairFailure(out io.Writer, stage string, err error, code int) int {
	result := repairCommandResult{
		SchemaVersion: 1,
		Status:        "failed",
		Stage:         stage,
		Detail:        err.Error(),
		Validation: repair.Validation{
			ExitCode: code,
			Stage:    stage,
			Status:   "failed",
			Detail:   err.Error(),
		},
	}
	_ = json.NewEncoder(out).Encode(result)
	return code
}
