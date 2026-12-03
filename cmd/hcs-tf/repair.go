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
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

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
	specData, err := os.ReadFile(expectedSpecPath)
	if err != nil {
		return writeRepairFailure(out, "spec", err, 2)
	}
	spec, decodeErr := generate.Decode(bytes.NewReader(specData))
	var c catalog.Catalog
	var providerLock []byte
	if decodeErr == nil {
		c, err = catalog.Load(root)
		if err != nil {
			return writeRepairFailure(out, "catalog", err, 2)
		}
		providerLock, err = readProviderLock(root)
		if err != nil {
			return writeRepairFailure(out, "catalog", err, 2)
		}
	}

	if err = os.MkdirAll(filepath.Dir(output), 0700); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	if err = os.Mkdir(output, 0700); err != nil {
		if os.IsExist(err) {
			saved, loadErr := loadRepairSession(output)
			if loadErr == nil && len(saved.Rounds) == 0 && saved.Intent == intent &&
				saved.ConfirmedSpecSHA256 == dataSHA256(specData) && saved.missingHandoff(output) {
				return publishRepairResult(output, saved, out)
			}
		}
		return writeRepairFailure(out, "workspace", err, 2)
	}
	confirmedDir := filepath.Join(output, "confirmed")
	if err = os.MkdirAll(confirmedDir, 0700); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	confirmedSpec := filepath.Join(confirmedDir, "spec.json")
	if err = os.WriteFile(confirmedSpec, specData, 0600); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	session := repairSession{
		SchemaVersion:       1,
		Intent:              intent,
		ConfirmedSpec:       confirmedSpec,
		ConfirmedSpecSHA256: dataSHA256(specData),
		Status:              repair.StatusReady,
		Rounds:              []repairRound{},
	}
	if decodeErr != nil {
		session.ExpectedValidation = repair.Validation{ExitCode: 1, Stage: "spec", Status: "failed", Detail: decodeErr.Error()}
		return finishRepairInit(output, session, out)
	}
	confirmedProject := filepath.Join(confirmedDir, "project")
	session.ExpectedGeneration, err = generate.Generate(c, spec, confirmedProject, providerLock)
	if err != nil {
		stage, code := generationFailure(err)
		session.ExpectedValidation = repair.Validation{ExitCode: code, Stage: stage, Status: "failed", Detail: err.Error()}
		return finishRepairInit(output, session, out)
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
	session.ConfirmedProject = confirmedProject
	session.ConfirmedAssertion = confirmedAssertion
	session.ConfirmedAssertionSHA256 = confirmedAssertionHash
	session.ExpectedValidation = validationSummary(&validationReport, code)
	return finishRepairInit(output, session, out)
}

func finishRepairInit(output string, session repairSession, out io.Writer) int {
	validation := session.ExpectedValidation
	code := validation.ExitCode
	if code != 0 {
		session.Status = repair.StatusHandoff
		session.HandoffReason = repair.ReasonExpectedSpecFailed
		if code == 2 {
			session.HandoffReason = repair.ReasonRuntimeFailure
		}
	}
	if err := persistRepairSession(output, session); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	return publishRepairResult(output, session, out)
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
	if _, err = os.Stat(filepath.Join(sessionPath, "session.json")); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	// The OS releases the lock if this process stops between creating an
	// attempt and saving its result. Never remove the shared lock file.
	lock, err := lockRepairSession(filepath.Join(sessionPath, ".repair.lock"))
	if err != nil {
		return writeRepairFailure(out, "workspace", fmt.Errorf("lock repair session: %w", err), 2)
	}
	defer lock.Close()
	session, err := loadRepairSession(sessionPath)
	if err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	if session.Status != repair.StatusReady && session.Status != repair.StatusNeedsRepair {
		if len(session.Rounds) > 0 && session.missingHandoff(sessionPath) {
			sum, err := fileSHA256(specPath)
			if err != nil {
				return writeRepairFailure(out, "spec", err, 2)
			}
			if sum == session.Rounds[len(session.Rounds)-1].SpecSHA256 {
				return publishRepairResult(sessionPath, session, out)
			}
		}
		return writeRepairFailure(out, "workspace", fmt.Errorf("repair session is %s and cannot accept another round", session.Status), 2)
	}
	if len(session.Rounds) >= 3 {
		return writeRepairFailure(out, "workspace", errors.New("repair session reached the maximum of 3 rounds"), 2)
	}
	c, err := catalog.Load(root)
	if err != nil {
		return writeRepairFailure(out, "catalog", err, 2)
	}
	confirmed, err := loadVerifiedRepairSpec(c, session)
	if err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	specData, err := os.ReadFile(specPath)
	if err != nil {
		return writeRepairFailure(out, "spec", err, 2)
	}
	providerLock, err := readProviderLock(root)
	if err != nil {
		return writeRepairFailure(out, "catalog", err, 2)
	}
	spec, decodeErr := generate.Decode(bytes.NewReader(specData))
	specHash := dataSHA256(specData)
	semanticFingerprint := specHash
	if decodeErr == nil {
		normalized, err := generate.NormalizeStringSets(c, spec)
		if err != nil {
			return writeRepairFailure(out, "catalog", err, 2)
		}
		semanticFingerprint, err = repair.SemanticFingerprint(normalized)
		if err != nil {
			return writeRepairFailure(out, "spec", err, 2)
		}
	}
	meaningfulChange := len(session.Rounds) != 0 &&
		session.Rounds[len(session.Rounds)-1].SemanticFingerprint != semanticFingerprint

	number := len(session.Rounds) + 1
	roundName := fmt.Sprintf("round-%d", number)
	roundDir := filepath.Join(sessionPath, roundName)
	if err = os.Mkdir(roundDir, 0700); os.IsExist(err) {
		// The session has no record for this number, so an interrupted
		// attempt owns the original directory. Preserve its evidence.
		roundDir, err = os.MkdirTemp(sessionPath, roundName+"-retry-")
	}
	if err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}
	storedSpec := filepath.Join(roundDir, "spec.json")
	if err = os.WriteFile(storedSpec, specData, 0600); err != nil {
		return writeRepairFailure(out, "workspace", err, 2)
	}

	round := repairRound{
		Number:                number,
		Spec:                  storedSpec,
		SpecSHA256:            specHash,
		SemanticFingerprint:   semanticFingerprint,
		MeaningfulChange:      meaningfulChange,
		ConfirmedAssertionSHA: session.ConfirmedAssertionSHA256,
	}
	validationReport := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	runs := filepath.Join(roundDir, "runs")
	var code int
	if decodeErr != nil {
		code = reportRepairFailure(&validationReport, runs, "spec", decodeErr, 1)
	} else {
		project := filepath.Join(roundDir, "project")
		round.Generation, err = generate.Generate(c, spec, project, providerLock)
		switch {
		case err != nil:
			stage, exitCode := generationFailure(err)
			code = reportRepairFailure(&validationReport, runs, stage, err, exitCode)
		default:
			if err = checkConfirmedResources(confirmed, spec); err != nil {
				code = reportRepairFailure(&validationReport, runs, "spec", err, 1)
			} else if err = copyFile(session.ConfirmedAssertion, filepath.Join(project, "mock.tftest.hcl")); err != nil {
				code = reportRepairFailure(&validationReport, runs, "workspace", err, 2)
			} else {
				round.Project = project
				code = validateProjectWithRuntime(root, project, runs, &validationReport, loadRuntime)
				if code == 0 {
					stage := validationReport.beginStage("approved_configuration")
					err := generate.CheckApprovedConfiguration(c, confirmed, spec)
					if err != nil {
						code = validationReport.failStage(stage, nil, nil, err, 1)
					} else {
						validationReport.finishStage(stage, nil, nil, 0, nil)
						validationReport.Stage = "test"
					}
					if err := persistValidationReport(&validationReport); err != nil {
						code = validationReport.fail(err, 2)
					}
				}
			}
		}
	}
	round.Report = validationReport.Report
	round.RunID = validationReport.RunID
	validation := validationSummary(&validationReport, code)
	round.Validation = validation
	if code != 0 {
		round.DiagnosticFingerprint = repair.DiagnosticFingerprint(validation.Stage, validation.Detail, validation.Diagnostics)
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
	return publishRepairResult(sessionPath, session, out)
}

func (s repairSession) terminal() bool {
	return s.Status == repair.StatusPassed || s.Status == repair.StatusHandoff
}

func (s repairSession) missingHandoff(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, "handoff.json"))
	return s.terminal() && os.IsNotExist(err)
}

// Publish only from the saved session so a retry can reproduce the original
// result without validating again or consuming a round.
func publishRepairResult(sessionPath string, session repairSession, out io.Writer) int {
	result := repairCommandResult{
		SchemaVersion:      1,
		Status:             session.Status,
		HandoffReason:      session.HandoffReason,
		Session:            sessionPath,
		ConfirmedSpec:      session.ConfirmedSpec,
		ConfirmedAssertion: session.ConfirmedAssertion,
		Validation:         session.ExpectedValidation,
	}
	if len(session.Rounds) > 0 {
		round := session.Rounds[len(session.Rounds)-1]
		result.Round, result.Project, result.Spec = round.Number, round.Project, round.Spec
		result.Validation = round.Validation
	}
	if session.terminal() {
		if err := writeRepairHandoff(sessionPath, session); err != nil {
			return writeRepairFailure(out, "workspace", err, 2)
		}
		result.Handoff = filepath.Join(sessionPath, "handoff.json")
	}
	if result.Validation.ExitCode != 0 {
		result.Stage = result.Validation.Stage
		result.Detail = result.Validation.Detail
	}
	_ = json.NewEncoder(out).Encode(result)
	return result.Validation.ExitCode
}

func reportRepairFailure(r *report, output, stage string, cause error, code int) int {
	if _, err := initializeValidationRun(output, r); err != nil {
		return r.fail(errors.Join(cause, err), 2)
	}
	r.failStage(r.beginStage(stage), nil, nil, cause, code)
	if err := persistValidationReport(r); err != nil {
		return r.fail(errors.Join(cause, err), 2)
	}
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

func checkConfirmedResources(confirmed, candidate generate.Spec) error {
	expected := make(map[string]bool, len(confirmed.Resources))
	for _, resource := range confirmed.Resources {
		expected[resource.Type+"."+resource.LogicalID] = true
	}
	var extra []string
	for _, resource := range candidate.Resources {
		address := resource.Type + "." + resource.LogicalID
		if !expected[address] {
			extra = append(extra, address)
		}
		delete(expected, address)
	}
	if len(expected) == 0 && len(extra) == 0 {
		return nil
	}
	slices.Sort(extra)
	return fmt.Errorf("candidate resources differ from the confirmed specification (unconfirmed: %s; missing: %s)",
		strings.Join(extra, ", "), strings.Join(slices.Sorted(maps.Keys(expected)), ", "))
}

func loadVerifiedRepairSpec(c catalog.Catalog, session repairSession) (generate.Spec, error) {
	specBytes, err := os.ReadFile(session.ConfirmedSpec)
	if err != nil {
		return generate.Spec{}, fmt.Errorf("read confirmed specification: %w", err)
	}
	if dataSHA256(specBytes) != session.ConfirmedSpecSHA256 {
		return generate.Spec{}, errors.New("confirmed specification changed during the repair session")
	}
	assertionHash, err := fileSHA256(session.ConfirmedAssertion)
	if err != nil {
		return generate.Spec{}, fmt.Errorf("read confirmed assertion: %w", err)
	}
	if assertionHash != session.ConfirmedAssertionSHA256 {
		return generate.Spec{}, errors.New("confirmed assertion changed during the repair session")
	}
	spec, err := generate.Decode(bytes.NewReader(specBytes))
	if err != nil {
		return generate.Spec{}, fmt.Errorf("decode confirmed specification: %w", err)
	}
	test, err := generate.AcceptanceTest(c, spec)
	if err != nil {
		return generate.Spec{}, fmt.Errorf("render confirmed acceptance test: %w", err)
	}
	if dataSHA256(test) != assertionHash {
		return generate.Spec{}, errors.New("confirmed assertion differs from the current generator; use repair init with the confirmed spec and a new output directory")
	}
	return spec, nil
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
	temp, err := os.CreateTemp(filepath.Dir(path), ".repair-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, writeErr := temp.Write(data)
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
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
