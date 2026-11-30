package main

import (
	"encoding/json"
	"flag"
	"io"
	"os"

	"hcs-tf/internal/release"
)

type result struct {
	Archive  string           `json:"archive,omitempty"`
	Manifest release.Manifest `json:"manifest,omitempty"`
	Schema   int              `json:"schema_version"`
	Status   string           `json:"status"`
	Stage    string           `json:"stage"`
	Detail   string           `json:"detail,omitempty"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

func run(args []string, out io.Writer) int {
	result := result{Schema: 1, Status: "failed", Stage: "usage"}
	defer func() { json.NewEncoder(out).Encode(result) }()

	flags := flag.NewFlagSet("hcs-release", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	workspace := flags.String("workspace", ".", "repository workspace")
	output := flags.String("out", "dist/releases", "release output directory")
	platform := flags.String("platform", "", "linux_amd64 or windows_amd64")
	version := flags.String("version", "", "release version")
	flags.Bool("json", true, "emit JSON")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		result.Detail = "invalid release arguments"
		return 2
	}
	if *platform == "" || *version == "" {
		result.Detail = "release requires --platform and --version"
		return 2
	}
	built, err := release.Build(release.Options{
		Workspace: *workspace,
		OutputDir: *output,
		Platform:  *platform,
		Version:   *version,
	})
	result.Stage = "package"
	if err != nil {
		result.Detail = err.Error()
		return 1
	}
	result.Archive = built.Archive
	result.Manifest = built.Manifest
	result.Status = "passed"
	return 0
}
