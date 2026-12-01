// Package repair defines the deterministic handoff rules used while an agent
// repairs a generated Terraform project.
package repair

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"hcs-tf/internal/generate"
)

const (
	StatusReady       = "ready"
	StatusNeedsRepair = "needs_repair"
	StatusPassed      = "passed"
	StatusHandoff     = "handoff"

	ReasonRepeatedDiagnostic = "repeated_diagnostic_without_meaningful_change"
	ReasonRoundLimit         = "round_limit_reached"
	ReasonRuntimeFailure     = "runtime_failure"
	ReasonExpectedSpecFailed = "confirmed_expectation_failed"
)

type Validation struct {
	ExitCode    int               `json:"exit_code"`
	Stage       string            `json:"stage"`
	Status      string            `json:"status,omitempty"`
	Detail      string            `json:"detail,omitempty"`
	Expected    int               `json:"expected,omitempty"`
	Passed      int               `json:"passed"`
	Diagnostics []json.RawMessage `json:"diagnostics,omitempty"`
}

type Round struct {
	Number                int        `json:"round"`
	MeaningfulChange      bool       `json:"meaningful_change"`
	SemanticFingerprint   string     `json:"semantic_fingerprint"`
	DiagnosticFingerprint string     `json:"diagnostic_fingerprint,omitempty"`
	Validation            Validation `json:"validation"`
}

type Decision struct {
	Status        string `json:"status"`
	HandoffReason string `json:"handoff_reason,omitempty"`
}

// Advance evaluates one completed repair round against the preceding history.
// A repeated diagnostic only ends the loop when the candidate specification has
// no material change. Three substantive failed rounds always end the loop.
func Advance(history []Round, current Round) Decision {
	if current.Validation.ExitCode == 0 {
		return Decision{Status: StatusPassed}
	}
	if current.Validation.ExitCode == 2 {
		return Decision{
			Status:        StatusHandoff,
			HandoffReason: ReasonRuntimeFailure,
		}
	}
	if len(history) != 0 {
		previous := history[len(history)-1]
		if current.DiagnosticFingerprint != "" &&
			current.DiagnosticFingerprint == previous.DiagnosticFingerprint &&
			!current.MeaningfulChange {
			return Decision{
				Status:        StatusHandoff,
				HandoffReason: ReasonRepeatedDiagnostic,
			}
		}
	}
	if current.Number >= 3 {
		return Decision{
			Status:        StatusHandoff,
			HandoffReason: ReasonRoundLimit,
		}
	}
	return Decision{Status: StatusNeedsRepair}
}

// SemanticFingerprint hashes repair-relevant specification content while
// ignoring resource order, display names, and descriptions. Hash equality
// therefore means that another round did not materially change the requested
// Terraform graph or inputs.
func SemanticFingerprint(spec generate.Spec) (string, error) {
	type variableDefinition struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	type resource struct {
		LogicalID string         `json:"logical_id"`
		Type      string         `json:"type"`
		Arguments map[string]any `json:"arguments"`
		Blocks    map[string]any `json:"blocks,omitempty"`
	}
	type canonicalSpec struct {
		SchemaVersion int                  `json:"schema_version"`
		Variables     []variableDefinition `json:"variables,omitempty"`
		Resources     []resource           `json:"resources"`
	}

	canonical := canonicalSpec{SchemaVersion: spec.SchemaVersion}
	for name, variable := range spec.Variables {
		canonical.Variables = append(canonical.Variables, variableDefinition{
			Name: name,
			Type: variable.Type,
		})
	}
	slices.SortFunc(canonical.Variables, func(a, b variableDefinition) int {
		return strings.Compare(a.Name, b.Name)
	})
	for _, item := range spec.Resources {
		blocks := make(map[string]any, len(item.Blocks))
		for name, entries := range item.Blocks {
			blocks[name] = removeDescriptions(entries)
		}
		canonical.Resources = append(canonical.Resources, resource{
			LogicalID: item.LogicalID,
			Type:      item.Type,
			Arguments: removeDescriptions(item.Arguments).(map[string]any),
			Blocks:    blocks,
		})
	}
	slices.SortFunc(canonical.Resources, func(a, b resource) int {
		return strings.Compare(a.LogicalID, b.LogicalID)
	})
	raw, err := json.Marshal(canonical)
	if err != nil {
		return "", fmt.Errorf("canonicalize repair specification: %w", err)
	}
	return sha256Hex(raw), nil
}

func removeDescriptions(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		cleaned := make(map[string]any, len(typed))
		for name, child := range typed {
			if name == "description" {
				continue
			}
			cleaned[name] = removeDescriptions(child)
		}
		return cleaned
	case []map[string]any:
		cleaned := make([]map[string]any, len(typed))
		for index, entry := range typed {
			cleaned[index] = removeDescriptions(entry).(map[string]any)
		}
		return cleaned
	case []any:
		cleaned := make([]any, len(typed))
		for index, entry := range typed {
			cleaned[index] = removeDescriptions(entry)
		}
		return cleaned
	default:
		return value
	}
}

// DiagnosticFingerprint identifies whether two runs produced the same
// actionable diagnostic. Source line movements are ignored because the
// independently generated assertion file is copied into each fresh project.
func DiagnosticFingerprint(stage, detail string, diagnostics []json.RawMessage) string {
	type diagnostic struct {
		Severity string `json:"severity"`
		Summary  string `json:"summary"`
		Detail   string `json:"detail"`
		Address  string `json:"address"`
	}
	items := make([]diagnostic, 0, len(diagnostics))
	for _, raw := range diagnostics {
		var item diagnostic
		if err := json.Unmarshal(raw, &item); err != nil {
			items = append(items, diagnostic{
				Severity: "raw",
				Detail:   strings.TrimSpace(string(raw)),
			})
			continue
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		items = append(items, diagnostic{Severity: "stage", Summary: stage, Detail: detail})
	}
	slices.SortFunc(items, func(a, b diagnostic) int {
		return strings.Compare(
			a.Severity+"\x00"+a.Summary+"\x00"+a.Detail+"\x00"+a.Address,
			b.Severity+"\x00"+b.Summary+"\x00"+b.Detail+"\x00"+b.Address,
		)
	})
	raw, err := json.Marshal(struct {
		Stage       string       `json:"stage"`
		Diagnostics []diagnostic `json:"diagnostics"`
	}{
		Stage:       stage,
		Diagnostics: items,
	})
	if err != nil {
		return sha256Hex([]byte(stage))
	}
	return sha256Hex(raw)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
