package release

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCurrentCandidateAcceptanceEvidence(t *testing.T) {
	var record struct {
		Version   string
		Terraform string
		Provider  string
		Archives  map[string]string
		Runs      []struct {
			Input    string
			Evidence string
			RunID    string `json:"run_id"`
			Platform string
		}
	}
	readJSON := func(path string, value any) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, value); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	readJSON(filepath.Join("..", "..", "reports", "m4-release-acceptance.json"), &record)
	archives := os.Getenv("HCS_TF_TEST_CURRENT_CANDIDATE_DIR")
	for _, suffix := range []string{"windows_amd64.zip", "linux_amd64.zip", "linux_amd64.tar.gz"} {
		name := "hcs-terraform_" + record.Version + "_" + suffix
		want := record.Archives[name]
		if hash, err := hex.DecodeString(want); err != nil || len(hash) != sha256.Size {
			t.Fatalf("%s: missing or invalid recorded SHA256", name)
		}
		if archives == "" {
			continue
		}
		path := filepath.Join(archives, name)
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.New()
		_, err = io.Copy(hash, file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if got := hex.EncodeToString(hash.Sum(nil)); got != want {
			t.Fatalf("%s: SHA256 %s differs from recorded %s", name, got, want)
		}
		sidecar, err := os.ReadFile(path + ".sha256")
		if err != nil || !slices.Equal(strings.Fields(string(sidecar)), []string{want, name}) {
			t.Fatalf("%s: sidecar differs from acceptance record (%v)", name, err)
		}
	}
	evidence := os.Getenv("HCS_TF_TEST_ACCEPTANCE_RUNS")
	missing := map[[2]string]bool{
		{"windows_amd64", "text"}:    true,
		{"windows_amd64", "diagram"}: true,
		{"linux_amd64", "text"}:      true,
		{"linux_amd64", "diagram"}:   true,
	}
	runIDs := make(map[string]bool)
	paths := make(map[string]bool)
	for _, run := range record.Runs {
		key := [2]string{run.Platform, run.Input}
		if run.RunID == "" || run.Evidence == "" || !missing[key] || runIDs[run.RunID] || paths[run.Evidence] {
			t.Fatalf("invalid or duplicate acceptance run: %+v", run)
		}
		delete(missing, key)
		runIDs[run.RunID] = true
		paths[run.Evidence] = true
		if evidence == "" {
			continue
		}
		var report struct {
			Version   string `json:"cli_version"`
			Terraform string `json:"terraform_version"`
			Provider  string `json:"provider_version"`
			RunID     string `json:"run_id"`
			Platform  string
			Status    string
			Stage     string
			Passed    int
			Expected  int
		}
		readJSON(filepath.Join(evidence, filepath.FromSlash(run.Evidence)), &report)
		if report.Version != record.Version || report.Terraform != record.Terraform || report.Provider != record.Provider ||
			report.RunID != run.RunID || report.Platform != run.Platform ||
			report.Status != "passed" || report.Stage != "test" || report.Passed != 1 || report.Expected != 1 {
			t.Fatalf("%s: report does not match the recorded mock plan: %+v", run.Evidence, report)
		}
	}
	if len(missing) != 0 {
		t.Fatalf("missing mock plan evidence for %v", missing)
	}
}
