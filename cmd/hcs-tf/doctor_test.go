package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDoctorRejectsMissingRuntime(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"doctor", "--bundle", t.TempDir(), "--json"}, &out)
	var r struct{ Status, Stage string }
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if code != 2 || r.Status != "failed" || r.Stage != "integrity" {
		t.Fatalf("%d %s", code, out.String())
	}
}
func TestDoctorLoadsActualSchema(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to an assembled M0 package")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := run([]string{"doctor", "--bundle", root, "--json"}, &out)
	var r struct{ Status, Stage string }
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if code != 0 || r.Status != "passed" || r.Stage != "schema" {
		t.Fatalf("%d %s", code, out.String())
	}
}
