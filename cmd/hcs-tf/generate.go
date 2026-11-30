package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"

	"hcs-tf/internal/catalog"
	"hcs-tf/internal/generate"
)

func runGenerate(args []string, out io.Writer) int {
	return runGenerateWithExecutable(args, out, "")
}

func runGenerateWithExecutable(args []string, out io.Writer, executable string) int {
	fail := func(stage string, err error, code int) int {
		json.NewEncoder(out).Encode(report{SchemaVersion: 1, Status: "failed", Stage: stage, Detail: err.Error()})
		return code
	}
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("bundle", "", "package directory containing bundle and manifests")
	specPath := flags.String("spec", "", "versioned spec.json input")
	output := flags.String("out", "", "new project directory")
	flags.Bool("json", true, "emit JSON")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return fail("usage", errors.New("invalid generate arguments"), 2)
	}
	if *specPath == "" || *output == "" {
		return fail("usage", errors.New("generate requires --spec and --out"), 2)
	}
	bundleRoot, err := resolveBundleRoot(executable, *root)
	if err != nil {
		return fail("catalog", err, 2)
	}
	c, err := catalog.Load(bundleRoot)
	if err != nil {
		return fail("catalog", err, 2)
	}
	file, err := os.Open(*specPath)
	if err != nil {
		return fail("spec", err, 2)
	}
	defer file.Close()
	spec, err := generate.Decode(file)
	if err != nil {
		return fail("spec", err, 1)
	}
	providerLock, err := readProviderLock(bundleRoot)
	if err != nil {
		return fail("catalog", err, 2)
	}
	result, err := generate.Generate(c, spec, *output, providerLock)
	if err != nil {
		return fail("generate", err, 1)
	}
	if err := json.NewEncoder(out).Encode(result); err != nil {
		return 2
	}
	return 0
}
