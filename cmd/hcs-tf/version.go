package main

import (
	"encoding/json"
	"flag"
	"io"
	"runtime"

	"hcs-tf/internal/catalog"
)

var Version = "dev"

type versionReport struct {
	SchemaVersion    int    `json:"schema_version"`
	Status           string `json:"status"`
	CLIVersion       string `json:"cli_version"`
	Platform         string `json:"platform"`
	TerraformVersion string `json:"terraform_version"`
	Provider         string `json:"provider"`
	ProviderVersion  string `json:"provider_version"`
}

func runVersion(args []string, out io.Writer) int {
	result := versionReport{
		SchemaVersion:    1,
		Status:           "failed",
		CLIVersion:       Version,
		Platform:         runtime.GOOS + "_" + runtime.GOARCH,
		TerraformVersion: "1.17.1",
		Provider:         catalog.Address,
		ProviderVersion:  catalog.Version,
	}
	defer func() { json.NewEncoder(out).Encode(result) }()
	flags := flag.NewFlagSet("version", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Bool("json", true, "emit JSON")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return 2
	}
	result.Status = "passed"
	return 0
}
