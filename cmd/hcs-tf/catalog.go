package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"

	"hcs-tf/internal/catalog"
)

func runCatalog(args []string, out io.Writer) int {
	fail := func(stage string, err error, code int) int {
		json.NewEncoder(out).Encode(report{SchemaVersion: 1, Status: "failed", Stage: stage, Detail: err.Error()})
		return code
	}
	if len(args) == 0 || args[0] != "list" {
		return fail("usage", errors.New("expected catalog list"), 2)
	}
	exe, err := os.Executable()
	if err != nil {
		return fail("catalog", err, 2)
	}
	opts := flag.NewFlagSet("catalog "+args[0], flag.ContinueOnError)
	opts.SetOutput(io.Discard)
	root := opts.String("bundle", filepath.Dir(exe), "package directory containing bundle and manifests")
	opts.Bool("json", true, "emit JSON")
	if err = opts.Parse(args[1:]); err != nil {
		return fail("usage", err, 2)
	}
	if opts.NArg() != 0 {
		return fail("usage", errors.New("unexpected catalog arguments"), 2)
	}
	c, err := catalog.Load(*root)
	if err != nil {
		return fail("catalog", err, 2)
	}
	if err = json.NewEncoder(out).Encode(c.List()); err != nil {
		return 2
	}
	return 0
}
