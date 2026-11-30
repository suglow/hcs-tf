package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"strings"

	"hcs-tf/internal/catalog"
)

func runCatalog(args []string, out io.Writer) int {
	return runCatalogWithExecutable(args, out, "")
}

func runCatalogWithExecutable(args []string, out io.Writer, executable string) int {
	fail := func(stage string, err error, code int) int {
		json.NewEncoder(out).Encode(report{SchemaVersion: 1, Status: "failed", Stage: stage, Detail: err.Error()})
		return code
	}
	if len(args) == 0 || (args[0] != "list" && args[0] != "show") {
		return fail("usage", errors.New("expected catalog list or catalog show NAME"), 2)
	}
	opts := flag.NewFlagSet("catalog "+args[0], flag.ContinueOnError)
	opts.SetOutput(io.Discard)
	root := opts.String("bundle", "", "package directory containing bundle and manifests")
	opts.Bool("json", true, "emit JSON")
	var kind, name string
	tail := args[1:]
	if args[0] == "show" {
		opts.StringVar(&kind, "kind", "resource", "resource or data-source")
		if len(tail) > 0 && !strings.HasPrefix(tail[0], "-") {
			name, tail = tail[0], tail[1:]
		}
	}
	if err := opts.Parse(tail); err != nil {
		return fail("usage", err, 2)
	}
	if args[0] == "show" && name == "" && opts.NArg() == 1 {
		name = opts.Arg(0)
	} else if opts.NArg() != 0 {
		return fail("usage", errors.New("unexpected catalog arguments"), 2)
	}
	if args[0] == "show" {
		if name == "" {
			return fail("usage", errors.New("catalog show requires a type name"), 2)
		}
		if kind != "resource" && kind != "data-source" {
			return fail("usage", errors.New("kind must be resource or data-source"), 2)
		}
	}
	bundleRoot, err := resolveBundleRoot(executable, *root)
	if err != nil {
		return fail("catalog", err, 2)
	}
	c, err := catalog.Load(bundleRoot)
	if err != nil {
		return fail("catalog", err, 2)
	}
	var response any
	if args[0] == "list" {
		response = c.List()
	} else {
		entry, err := c.Show(name, kind)
		if err != nil {
			return fail("catalog", err, 1)
		}
		response = entry
	}
	if err = json.NewEncoder(out).Encode(response); err != nil {
		return 2
	}
	return 0
}
