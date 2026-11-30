package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const catalogRoot = "../../m0-poc"
const schemaPath = "bundle/catalog/providers-schema.json"
const sourceManifest = "manifests/sources.json"

func catalogCommand(t *testing.T, root string, args ...string) (int, []byte) {
	t.Helper()
	var out bytes.Buffer
	argv := append([]string{"catalog"}, args...)
	code := run(append(argv, "--bundle", root, "--json"), &out)
	if !json.Valid(out.Bytes()) {
		t.Fatalf("invalid JSON: %s", out.Bytes())
	}
	return code, out.Bytes()
}

func TestCatalogListMatchesBundledSchema(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(catalogRoot, schemaPath))
	if err != nil {
		t.Fatal(err)
	}
	var exported struct {
		Providers map[string]struct {
			Resources map[string]json.RawMessage `json:"resource_schemas"`
			Data      map[string]json.RawMessage `json:"data_source_schemas"`
		} `json:"provider_schemas"`
	}
	if err = json.Unmarshal(raw, &exported); err != nil {
		t.Fatal(err)
	}
	code, out := catalogCommand(t, catalogRoot, "list")
	var got struct {
		Version   string `json:"provider_version"`
		Resources []string
		Data      []string `json:"data_sources"`
	}
	if err = json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if code != 0 || got.Version != "2.4.29" {
		t.Fatalf("exit %d: %s", code, out)
	}
	p := exported.Providers[address]
	check := func(names []string, schema map[string]json.RawMessage) {
		t.Helper()
		if len(names) != len(schema) || !slices.IsSorted(names) || len(slices.Compact(slices.Clone(names))) != len(names) {
			t.Fatalf("invalid or unordered name list: %d entries", len(names))
		}
		for _, n := range names {
			if schema[n] == nil {
				t.Fatalf("unexpected entry %s", n)
			}
		}
	}
	check(got.Resources, p.Resources)
	check(got.Data, p.Data)
}

func TestCatalogRejectsMismatchedBundle(t *testing.T) {
	for _, tc := range []struct{ name, manifest, schema, detail string }{
		{"wrong version", `{"hcs_provider_version":"2.4.28","terraform_version":"1.17.1"}`, "{}", "2.4.28"},
		{"wrong schema", `{"hcs_provider_version":"2.4.29","terraform_version":"1.17.1"}`, "{}", "SHA256"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for path, contents := range map[string]string{sourceManifest: tc.manifest, schemaPath: tc.schema} {
				path = filepath.Join(root, path)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			code, out := catalogCommand(t, root, "list")
			if code != 2 || !strings.Contains(string(out), tc.detail) {
				t.Fatalf("%d %s", code, out)
			}
		})
	}
}
