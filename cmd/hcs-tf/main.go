package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type report struct {
	SchemaVersion int    `json:"schema_version"`
	Status        string `json:"status"`
	Stage         string `json:"stage"`
	Detail        string `json:"detail,omitempty"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdout)) }
func run(args []string, out io.Writer) int {
	result := report{SchemaVersion: 1, Status: "failed", Stage: "usage"}
	defer func() { json.NewEncoder(out).Encode(result) }()
	if len(args) == 0 || args[0] != "doctor" {
		result.Detail = "expected doctor"
		return 2
	}
	exe, err := os.Executable()
	if err != nil {
		result.Detail = err.Error()
		return 2
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("bundle", filepath.Dir(exe), "package directory containing bundle and manifests")
	flags.Bool("json", true, "emit JSON")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		result.Detail = "invalid command arguments"
		return 2
	}
	result.Stage = "integrity"
	rt, err := loadRuntime(*root)
	if err != nil {
		result.Detail = err.Error()
		return 2
	}
	work, err := os.MkdirTemp("", "hcs-tf-")
	if err != nil {
		result.Detail = err.Error()
		return 2
	}
	defer os.RemoveAll(work)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	result.Stage = "init"
	if err := rt.configure(work); err != nil {
		result.Detail = err.Error()
		return 2
	}
	if err := os.WriteFile(filepath.Join(work, "main.tf"), []byte(providerConfig), 0600); err != nil {
		result.Detail = err.Error()
		return 2
	}
	if _, err := rt.exec(ctx, work, "init", "-backend=false", "-input=false", "-no-color"); err != nil {
		result.Detail = err.Error()
		return 2
	}
	result.Stage = "schema"
	raw, err := rt.exec(ctx, work, "providers", "schema", "-json")
	if err != nil {
		result.Detail = err.Error()
		return 2
	}
	var schema struct {
		Providers map[string]json.RawMessage `json:"provider_schemas"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil || schema.Providers[address] == nil {
		result.Detail = fmt.Sprintf("missing schema for %s", address)
		return 2
	}
	result.Status = "passed"
	return 0
}
