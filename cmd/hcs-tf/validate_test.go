package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateActualProjects(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	for _, tc := range []struct {
		name, fixture, before, after, stage string
		code                                int
	}{
		{"vpc", "vpc", "", "", "test", 0}, {"subnet", "subnet", "", "", "test", 0},
		{"bad attribute", "vpc", "name =", "namo =", "validate", 1},
		{"failed assertion", "vpc", "m0-vpc", "other-vpc", "test", 1},
		{"implicit apply", "vpc", "command = plan", "", "preflight", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := t.TempDir()
			for _, name := range []string{"main.tf", "mock.tftest.hcl"} {
				data, err := os.ReadFile(filepath.Join(root, "fixtures", tc.fixture, name))
				if err != nil {
					t.Fatal(err)
				}
				if tc.before != "" && (name == "main.tf" || tc.stage == "preflight") {
					data = []byte(strings.ReplaceAll(string(data), tc.before, tc.after))
				}
				if err = os.WriteFile(filepath.Join(src, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			code := run([]string{"validate", "--bundle", root, "--project", src, "--out", t.TempDir(), "--json"}, &out)
			var r struct {
				Stage, Report string
				Passed        int
				Diagnostics   []struct {
					Range struct {
						Filename string
						Start    struct{ Line int }
					}
				}
			}
			if err := json.Unmarshal(out.Bytes(), &r); err != nil {
				t.Fatal(err)
			}
			if code != tc.code || r.Stage != tc.stage {
				t.Fatalf("exit %d %s", code, out.String())
			}
			if code == 0 && r.Passed != 1 {
				t.Fatal(out.String())
			}
			if tc.stage == "validate" && (len(r.Diagnostics) == 0 || r.Diagnostics[0].Range.Filename != "main.tf" || r.Diagnostics[0].Range.Start.Line == 0) {
				t.Fatal(out.String())
			}
			if _, err := os.Stat(r.Report); err != nil {
				t.Fatal(err)
			}
			persistedData, err := os.ReadFile(r.Report)
			if err != nil {
				t.Fatal(err)
			}
			var persisted report
			if err = json.Unmarshal(persistedData, &persisted); err != nil {
				t.Fatal(err)
			}
			if persisted.RunID == "" || persisted.CLIVersion == "" ||
				persisted.TerraformVersion != "1.17.1" ||
				persisted.ProviderVersion != "2.4.29" || persisted.Platform == "" {
				t.Fatalf("incomplete persisted metadata: %s", persistedData)
			}
			if len(persisted.Stages) == 0 || persisted.Stages[len(persisted.Stages)-1].Name != tc.stage {
				t.Fatalf("unexpected persisted stages: %s", persistedData)
			}
			for index, stage := range persisted.Stages {
				last := index == len(persisted.Stages)-1
				wantFailed := last && code != 0
				if (stage.Status == "failed") != wantFailed {
					t.Fatalf("stage %s status %q: %s", stage.Name, stage.Status, persistedData)
				}
				if stage.Name != "workspace" && stage.Name != "preflight" && stage.Name != "integrity" {
					if stage.OutputFile == "" || stage.StderrFile == "" {
						t.Fatalf("stage %s did not retain output paths: %s", stage.Name, persistedData)
					}
				}
			}
			if _, err := os.Stat(filepath.Join(src, ".terraform")); !os.IsNotExist(err) {
				t.Fatal("input was modified")
			}
		})
	}
}

func TestValidateUsesTheProjectProviderLock(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	src := t.TempDir()
	for _, name := range []string{"main.tf", "mock.tftest.hcl"} {
		data, err := os.ReadFile(filepath.Join(root, "fixtures", "vpc", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	lock := []byte(`provider "registry.terraform.io/huaweicloud/hcs" {
  version     = "9.9.9"
  constraints = "9.9.9"
  hashes = [
    "h1:invalid-project-lock",
  ]
}
`)
	lockPath := filepath.Join(src, ".terraform.lock.hcl")
	if err := os.WriteFile(lockPath, lock, 0600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	code := run([]string{"validate", "--bundle", root, "--project", src, "--out", t.TempDir(), "--json"}, &out)
	if code != 1 {
		t.Fatalf("validate exit %d, want project init failure 1: %s", code, out.String())
	}
	var result report
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Stage != "init" {
		t.Fatalf("failure stage %q, want init: %s", result.Stage, out.String())
	}
	after, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(lock, after) {
		t.Fatal("validate modified the input provider lock")
	}
}
