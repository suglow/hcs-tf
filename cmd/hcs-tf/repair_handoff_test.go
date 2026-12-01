package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hcs-tf/internal/repair"
)

type obstructSessionSave struct {
	repairAcceptanceRuntime
	sessionFile string
}

func (r obstructSessionSave) exec(ctx context.Context, dir string, args ...string) ([]byte, []byte, error) {
	if args[0] == "test" {
		if err := os.Rename(r.sessionFile, r.sessionFile+".saved"); err != nil {
			return nil, nil, err
		}
		if err := os.Mkdir(r.sessionFile, 0700); err != nil {
			return nil, nil, err
		}
	}
	return r.repairAcceptanceRuntime.exec(ctx, dir, args...)
}

func TestRepairRetriesAfterSessionWriteFailure(t *testing.T) {
	spec, session := initializeRepairSession(t, t.TempDir())
	sessionFile := filepath.Join(session, "session.json")
	args := []string{"run", "--session", session, "--spec", spec}
	var output bytes.Buffer
	code := runRepairWithRuntime(args, &output, "", catalogRoot, func(string) (terraformRuntime, error) {
		return obstructSessionSave{sessionFile: sessionFile}, nil
	})
	if code != 2 || !bytes.Contains(output.Bytes(), []byte("rename ")) {
		t.Fatalf("expected session persistence failure, exit %d: %s", code, output.String())
	}
	if err := os.Remove(sessionFile); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(sessionFile+".saved", sessionFile); err != nil {
		t.Fatal(err)
	}
	reports, err := filepath.Glob(filepath.Join(session, "round-1", "runs", "hcs-run-*", "report.json"))
	if err != nil || len(reports) != 1 {
		t.Fatalf("first attempt should retain its report: %v (%v)", reports, err)
	}
	original, err := os.ReadFile(reports[0])
	if err != nil {
		t.Fatal(err)
	}
	code, result, raw := runAcceptanceRepair(t, args...)
	if code != 0 || result.Round != 1 || result.Status != repair.StatusPassed {
		t.Fatalf("retry exit %d: %s", code, raw)
	}
	h := readRepairHandoff(t, result.Handoff)
	if len(h.Rounds) != 1 || h.Rounds[0].Report == reports[0] {
		t.Fatalf("expected one completed round with distinct evidence: %+v", h.Rounds)
	}
	retained, err := os.ReadFile(reports[0])
	if err != nil || !bytes.Equal(original, retained) {
		t.Fatalf("retry changed original attempt evidence: %v", err)
	}
}

func TestRepairDoesNotRetryAnotherActiveRun(t *testing.T) {
	spec, session := initializeRepairSession(t, t.TempDir())
	args := []string{"run", "--session", session, "--spec", spec}
	var output bytes.Buffer
	code := runRepairWithRuntime(args, &output, "", catalogRoot, func(string) (terraformRuntime, error) {
		code, result, raw := runAcceptanceRepair(t, args...)
		if code != 2 || result.Stage != "workspace" || !strings.Contains(result.Detail, "lock repair session") {
			t.Errorf("parallel run exit %d: %s", code, raw)
		}
		return repairAcceptanceRuntime{}, nil
	})
	if code != 0 {
		t.Fatalf("original run exit %d: %s", code, output.String())
	}
	saved := readRepairHandoff(t, filepath.Join(session, "handoff.json"))
	if len(saved.Rounds) != 1 {
		t.Fatalf("expected a single completed round: %+v", saved)
	}
}

func TestRepairRestoresMissingTerminalHandoff(t *testing.T) {
	for _, status := range []string{repair.StatusPassed, repair.StatusHandoff} {
		t.Run(status, func(t *testing.T) {
			spec, session := initializeRepairSession(t, t.TempDir())
			wantCode, wantRound := 0, 1
			if status == repair.StatusHandoff {
				spec = writeRepairCandidate(t, "application", "compute", "wrong")
				wantCode, wantRound = 1, 2
				code, first, raw := runAcceptanceRepair(t, "run", "--session", session, "--spec", spec)
				if code != 1 || first.Status != repair.StatusNeedsRepair {
					t.Fatalf("first failure exit %d: %s", code, raw)
				}
			}
			handoff := filepath.Join(session, "handoff.json")
			if err := os.Mkdir(handoff, 0700); err != nil {
				t.Fatal(err)
			}
			code, _, raw := runAcceptanceRepair(t, "run", "--session", session, "--spec", spec)
			if code != 2 {
				t.Fatalf("handoff write failure exit %d: %s", code, raw)
			}
			record, err := os.ReadFile(filepath.Join(session, "session.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err = os.Remove(handoff); err != nil {
				t.Fatal(err)
			}
			different := writeGenerateSpec(t, "{}")
			if code, _, _ := runAcceptanceRepair(t, "run", "--session", session, "--spec", different); code != 2 {
				t.Fatal("returned the previous result for a different candidate")
			}
			code, result, raw := runAcceptanceRepair(t, "run", "--session", session, "--spec", spec)
			if code != wantCode || result.Status != status || result.Round != wantRound || result.Handoff != handoff {
				t.Fatalf("retry exit %d: %s", code, raw)
			}
			data, err := os.ReadFile(handoff)
			if err != nil || !bytes.Equal(data, record) {
				t.Fatalf("recovery did not preserve the terminal record: %v", err)
			}
		})
	}
}

func TestRepairInitRestoresMissingFailedConfirmationHandoff(t *testing.T) {
	spec := writeGenerateSpec(t, "{")
	dir := filepath.Join(t.TempDir(), "session")
	args := []string{"init", "--expected-spec", spec, "--intent", "Keep original intent", "--out", dir}
	code, result, raw := runAcceptanceRepair(t, args...)
	if code != 1 || result.Status != repair.StatusHandoff {
		t.Fatalf("init exit %d: %s", code, raw)
	}
	if err := os.Remove(result.Handoff); err != nil {
		t.Fatal(err)
	}
	code, retried, raw := runAcceptanceRepair(t, args...)
	if code != 1 || retried.Handoff != result.Handoff || retried.HandoffReason != result.HandoffReason {
		t.Fatalf("retry exit %d: %s", code, raw)
	}
	if _, err := os.Stat(retried.Handoff); err != nil {
		t.Fatal(err)
	}
}
