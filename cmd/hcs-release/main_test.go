package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRunRejectsMissingReleaseArguments(t *testing.T) {
	var out bytes.Buffer
	code := run(nil, &out)
	if code != 2 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	var result struct {
		Status string
		Stage  string
		Detail string
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != "failed" || result.Stage != "usage" || result.Detail == "" {
		t.Fatalf("unexpected result: %s", out.String())
	}
}
