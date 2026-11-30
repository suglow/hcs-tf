package main

import (
	"bytes"
	"encoding/json"
	"runtime"
	"testing"
)

func TestVersionReportsPinnedRuntimeMetadata(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"version", "--json"}, &out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	var result struct {
		SchemaVersion    int    `json:"schema_version"`
		Status           string `json:"status"`
		CLI              string `json:"cli_version"`
		Platform         string `json:"platform"`
		TerraformVersion string `json:"terraform_version"`
		Provider         string `json:"provider"`
		ProviderVersion  string `json:"provider_version"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.SchemaVersion != 1 || result.Status != "passed" || result.CLI == "" ||
		result.Platform != runtime.GOOS+"_"+runtime.GOARCH ||
		result.TerraformVersion != "1.17.1" || result.Provider != address || result.ProviderVersion != "2.4.29" {
		t.Fatalf("unexpected version metadata: %s", out.String())
	}
}
