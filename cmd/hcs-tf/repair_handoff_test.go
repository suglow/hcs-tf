package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"hcs-tf/internal/repair"
)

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
