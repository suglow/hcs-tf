package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const legacyTestConfig = `terraform {
  required_version = "~> 0.12.31"
  required_providers {
    hcs = "= 2.4.29"
  }
}
`

func TestPrepareProject(t *testing.T) {
	base, err := os.ReadFile("../../m0-poc/fixtures/vpc/mock.tftest.hcl")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, config, test string
		ok                 bool
	}{
		{"fixture", providerConfig, string(base), true},
		{"legacy deployment", legacyTestConfig + "variable \"region\" {}\n", string(base), true},
		{"legacy wrong version", strings.Replace(legacyTestConfig, "2.4.29", "2.4.28", 1), string(base), false},
		{"legacy extra block", strings.Replace(legacyTestConfig, "  required_providers", "  backend \"local\" {}\n  required_providers", 1), string(base), false},
		{"empty", providerConfig, "", false},
		{"apply", providerConfig, strings.Replace(string(base), "command = plan", "command = apply", 1), false},
		{"implicit apply", providerConfig, strings.Replace(string(base), "command = plan", "", 1), false},
		{"real binding", providerConfig, strings.Replace(string(base), "command = plan", "command = plan\n providers = {hcs = hcs.real}", 1), false},
		{"targeted plan override", providerConfig, `mock_provider "hcs" {}
run "targeted" {
  command = plan
  override_resource {
    target          = hcs_vpc.example
    override_during = plan
    values = {
      id = "unique-vpc-id"
    }
  }
}`, true},
		{"no mock", providerConfig, "run \"x\" { command = plan }", false},
		{"remote module", providerConfig + "module \"other\" { source = \"example.org/a/b/c\" }", string(base), false},
		{"extra provider", strings.Replace(providerConfig, "hcs = {", "other = { source = \"other/cloud\" }\n hcs = {", 1), string(base), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			dst := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(tc.config), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "mock.tftest.hcl"), []byte(tc.test), 0600); err != nil {
				t.Fatal(err)
			}
			n, err := prepareProject(dir, dst)
			if (err == nil) != tc.ok || (tc.ok && n != 1) {
				t.Fatalf("runs=%d err=%v", n, err)
			}
			if tc.name == "legacy deployment" {
				staged, err := os.ReadFile(filepath.Join(dst, "main.tf"))
				if err != nil || string(staged) != providerConfig+"variable \"region\" {}\n" {
					t.Fatalf("validation copy did not retain the non-provider configuration: %s (%v)", staged, err)
				}
			}
		})
	}
}
