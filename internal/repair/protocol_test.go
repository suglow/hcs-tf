package repair

import (
	"encoding/json"
	"testing"

	"hcs-tf/internal/generate"
)

func testSpec() generate.Spec {
	return generate.Spec{
		SchemaVersion: generate.SchemaVersion,
		Name:          "web-service",
		Variables: map[string]generate.Variable{
			"ops_security_group_id": {
				Type:        "string",
				Description: "Tenant operations security group",
			},
		},
		Resources: []generate.Resource{
			{
				LogicalID: "web",
				Type:      "hcs_networking_secgroup",
				Arguments: map[string]any{
					"name":        "web",
					"description": "Web traffic",
				},
			},
			{
				LogicalID: "server",
				Type:      "hcs_ecs_compute_instance",
				Arguments: map[string]any{
					"name": "server",
					"security_group_ids": []any{
						map[string]any{"$ref": "web.id"},
						map[string]any{"$var": "ops_security_group_id"},
					},
				},
			},
		},
	}
}

func TestSemanticFingerprintIgnoresCosmeticChanges(t *testing.T) {
	first := testSpec()
	second := testSpec()
	second.Name = "renamed-for-another-repair-round"
	second.Variables["ops_security_group_id"] = generate.Variable{
		Type:        "string",
		Description: "Rewritten description",
	}
	second.Resources[0].Arguments["description"] = "Rewritten resource description"

	firstHash, err := SemanticFingerprint(first)
	if err != nil {
		t.Fatal(err)
	}
	secondHash, err := SemanticFingerprint(second)
	if err != nil {
		t.Fatal(err)
	}
	if firstHash != secondHash {
		t.Fatalf("cosmetic changes altered the repair fingerprint:\n%s\n%s", firstHash, secondHash)
	}
}

func TestSemanticFingerprintTracksConfirmedRelationships(t *testing.T) {
	first := testSpec()
	second := testSpec()
	second.Resources[1].Arguments["security_group_ids"] = []any{
		map[string]any{"$ref": "web.id"},
	}

	firstHash, err := SemanticFingerprint(first)
	if err != nil {
		t.Fatal(err)
	}
	secondHash, err := SemanticFingerprint(second)
	if err != nil {
		t.Fatal(err)
	}
	if firstHash == secondHash {
		t.Fatal("removing a confirmed relationship did not alter the repair fingerprint")
	}
}

func TestSemanticFingerprintIgnoresResourceOrder(t *testing.T) {
	first := testSpec()
	second := testSpec()
	second.Resources[0], second.Resources[1] = second.Resources[1], second.Resources[0]

	firstHash, err := SemanticFingerprint(first)
	if err != nil {
		t.Fatal(err)
	}
	secondHash, err := SemanticFingerprint(second)
	if err != nil {
		t.Fatal(err)
	}
	if firstHash != secondHash {
		t.Fatal("resource ordering altered the repair fingerprint")
	}
}

func TestDiagnosticFingerprintIgnoresSourceLocations(t *testing.T) {
	first := []json.RawMessage{
		json.RawMessage(`{"severity":"error","summary":"Test assertion failed","detail":"security_group_ids must contain the confirmed member","address":"hcs_ecs_compute_instance.app","range":{"filename":"mock.tftest.hcl","start":{"line":66}}}`),
	}
	second := []json.RawMessage{
		json.RawMessage(`{"severity":"error","summary":"Test assertion failed","detail":"security_group_ids must contain the confirmed member","address":"hcs_ecs_compute_instance.app","range":{"filename":"mock.tftest.hcl","start":{"line":82}}}`),
	}
	if DiagnosticFingerprint("test", "", first) != DiagnosticFingerprint("test", "", second) {
		t.Fatal("source line movement changed the diagnostic fingerprint")
	}
}

func TestDiagnosticFingerprintTracksMeaning(t *testing.T) {
	first := []json.RawMessage{
		json.RawMessage(`{"severity":"error","summary":"Test assertion failed","detail":"expected two members","address":"hcs_ecs_compute_instance.app"}`),
	}
	second := []json.RawMessage{
		json.RawMessage(`{"severity":"error","summary":"Test assertion failed","detail":"expected the web member","address":"hcs_ecs_compute_instance.app"}`),
	}
	if DiagnosticFingerprint("test", "", first) == DiagnosticFingerprint("test", "", second) {
		t.Fatal("different diagnostics received the same fingerprint")
	}
}

func TestAdvanceDecision(t *testing.T) {
	failed := func(number int, meaningful bool, fingerprint string) Round {
		return Round{
			Number:                number,
			MeaningfulChange:      meaningful,
			DiagnosticFingerprint: fingerprint,
			Validation: Validation{
				ExitCode: 1,
				Stage:    "test",
			},
		}
	}
	firstFailure := failed(1, false, "same")
	tests := []struct {
		name    string
		history []Round
		current Round
		status  string
		reason  string
	}{
		{
			name:    "first failure requests a repair",
			current: firstFailure,
			status:  StatusNeedsRepair,
		},
		{
			name:    "second identical diagnostic without meaningful change hands off",
			history: []Round{firstFailure},
			current: failed(2, false, "same"),
			status:  StatusHandoff,
			reason:  ReasonRepeatedDiagnostic,
		},
		{
			name:    "second identical diagnostic after meaningful change continues",
			history: []Round{firstFailure},
			current: failed(2, true, "same"),
			status:  StatusNeedsRepair,
		},
		{
			name:    "third failure after meaningful changes reaches the limit",
			history: []Round{firstFailure, failed(2, true, "same")},
			current: failed(3, true, "same"),
			status:  StatusHandoff,
			reason:  ReasonRoundLimit,
		},
		{
			name: "success completes the repair",
			history: []Round{
				firstFailure,
			},
			current: Round{
				Number: 2,
				Validation: Validation{
					ExitCode: 0,
					Stage:    "test",
				},
			},
			status: StatusPassed,
		},
		{
			name: "runtime failure hands off without another repair",
			current: Round{
				Number: 1,
				Validation: Validation{
					ExitCode: 2,
					Stage:    "init",
				},
			},
			status: StatusHandoff,
			reason: ReasonRuntimeFailure,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			decision := Advance(tc.history, tc.current)
			if decision.Status != tc.status || decision.HandoffReason != tc.reason {
				t.Fatalf("got %+v, want status=%s reason=%s", decision, tc.status, tc.reason)
			}
		})
	}
}
