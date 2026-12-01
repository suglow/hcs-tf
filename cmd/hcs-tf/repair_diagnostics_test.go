package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hcs-tf/internal/repair"
)

func TestRepairHandsOffOnRepeatedMissingAttributes(t *testing.T) {
	_, session := initializeRepairSession(t, t.TempDir())
	candidate := writeGenerateSpec(t, `{"schema_version":1,"name":"missing","resources":[{"logical_id":"subnet","type":"hcs_vpc_subnet","arguments":{}}]}`)
	for i := 1; i <= 2; i++ {
		code, result, raw := runAcceptanceRepair(t, "run", "--session", session, "--spec", candidate)
		if code != 1 || result.Stage != "generate" {
			t.Fatalf("round %d exit %d: %s", i, code, raw)
		}
		errors := strings.Split(result.Detail, "\n")
		if len(errors) < 4 || !slices.IsSorted(errors) {
			t.Errorf("missing attributes should be reported in field order: %v", errors)
		}
		if i == 2 && result.HandoffReason != repair.ReasonRepeatedDiagnostic {
			t.Errorf("second identical failure did not hand off: %s", raw)
		}
	}
	saved := readRepairHandoff(t, filepath.Join(session, "session.json"))
	if saved.Rounds[1].MeaningfulChange || saved.Rounds[0].DiagnosticFingerprint != saved.Rounds[1].DiagnosticFingerprint {
		t.Fatal("unchanged candidate produced different diagnostics")
	}
}
