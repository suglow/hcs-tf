package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testProviderLock = `provider "registry.terraform.io/huaweicloud/hcs" {
  version     = "2.4.29"
  constraints = "2.4.29"
  hashes = [
    "h1:KBt9YkGTrDr6Xt4EV2vD1TK0KrG3O979BbIOcOSU5ys=",
    "h1:yaFAI8Dd1RpRRJtqr8WkFFXy9EWH6fuZ+fvrKi6joRE=",
  ]
}
`

func writePackageProviderLock(t *testing.T, contents string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "manifests"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(root, "manifests", "provider-lock.hcl"),
		[]byte(contents),
		0600,
	); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestReadProviderLockParsesExactHCL(t *testing.T) {
	tests := []struct {
		name, contents string
		wantError      bool
	}{
		{
			name:     "valid compact formatting",
			contents: strings.ReplaceAll(testProviderLock, "version     =", "version ="),
		},
		{
			name:      "truncated HCL",
			contents:  strings.TrimSuffix(testProviderLock, "}\n"),
			wantError: true,
		},
		{
			name: "required text only in comments",
			contents: `# provider "registry.terraform.io/huaweicloud/hcs"
# version     = "2.4.29"
# constraints = "2.4.29"
# "h1:KBt9YkGTrDr6Xt4EV2vD1TK0KrG3O979BbIOcOSU5ys="
# "h1:yaFAI8Dd1RpRRJtqr8WkFFXy9EWH6fuZ+fvrKi6joRE="
`,
			wantError: true,
		},
		{
			name:      "wrong provider version",
			contents:  strings.Replace(testProviderLock, `"2.4.29"`, `"9.9.9"`, 1),
			wantError: true,
		},
		{
			name: "extra hash",
			contents: strings.Replace(
				testProviderLock,
				`    "h1:yaFAI8Dd1RpRRJtqr8WkFFXy9EWH6fuZ+fvrKi6joRE=",`,
				`    "h1:yaFAI8Dd1RpRRJtqr8WkFFXy9EWH6fuZ+fvrKi6joRE=",
    "h1:unexpected=",`,
				1,
			),
			wantError: true,
		},
		{
			name: "unknown provider attribute",
			contents: strings.Replace(
				testProviderLock,
				`  hashes = [`,
				"  unexpected = true\n  hashes = [",
				1,
			),
			wantError: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := writePackageProviderLock(t, tc.contents)
			data, err := readProviderLock(root)
			if tc.wantError {
				if err == nil || !errors.Is(err, errPackageProviderLock) {
					t.Fatalf("readProviderLock error %v, want typed package lock error", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tc.contents {
				t.Fatal("validated provider lock bytes changed")
			}
		})
	}
}

type recordingProviderLockRuntime struct {
	reportContractRuntime
	initArgs []string
}

func (r *recordingProviderLockRuntime) exec(ctx context.Context, dir string, args ...string) ([]byte, []byte, error) {
	if len(args) != 0 && args[0] == "init" {
		r.initArgs = append([]string(nil), args...)
	}
	return r.reportContractRuntime.exec(ctx, dir, args...)
}

func TestValidationInitializesProviderLockReadOnly(t *testing.T) {
	project := writeReportProject(t)
	runtime := &recordingProviderLockRuntime{
		reportContractRuntime: reportContractRuntime{
			validateStdout: []byte(`{"valid":true,"error_count":0,"warning_count":0}`),
			testStdout: []byte(
				`{"type":"test_summary","test_summary":{"status":"pass","passed":1,"failed":0,"errored":0,"skipped":0}}`,
			),
		},
	}
	result := report{SchemaVersion: 1, Status: "failed", Stage: "workspace"}
	code := validateProjectWithRuntime(
		"unused",
		project,
		t.TempDir(),
		&result,
		func(string) (terraformRuntime, error) {
			return runtime, nil
		},
	)
	if code != 0 {
		t.Fatalf("exit %d: %+v", code, result)
	}
	if !containsString(runtime.initArgs, "-lockfile=readonly") {
		t.Fatalf("init args %v do not force the project lock to remain read-only", runtime.initArgs)
	}
}

func TestValidateRejectsCommentOnlyProjectProviderLock(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run Terraform")
	}
	project := t.TempDir()
	for _, name := range []string{"main.tf", "mock.tftest.hcl"} {
		data, err := os.ReadFile(filepath.Join(root, "fixtures", "vpc", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	lock := []byte("# no provider selections\n")
	lockPath := filepath.Join(project, ".terraform.lock.hcl")
	if err := os.WriteFile(lockPath, lock, 0600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	code := run([]string{
		"validate",
		"--bundle", root,
		"--project", project,
		"--out", t.TempDir(),
		"--json",
	}, &out)
	var result report
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if code != 1 || result.Stage != "init" {
		t.Fatalf("exit %d stage %q, want project init failure 1: %s", code, result.Stage, out.String())
	}
	after, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(lock, after) {
		t.Fatal("validate changed the project provider lock")
	}
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
