package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCatalogShowPreservesSchema(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(catalogRoot, schemaPath))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Providers map[string]struct {
			Resources map[string]json.RawMessage `json:"resource_schemas"`
			Data      map[string]json.RawMessage `json:"data_source_schemas"`
		} `json:"provider_schemas"`
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	provider := doc.Providers[address]
	for _, tc := range []struct{ name, kind, group string }{
		{"hcs_vpc_subnet", "resource", "resource_schemas"}, {"hcs_ecs_compute_instance", "resource", "resource_schemas"}, {"hcs_vpc_subnet", "data-source", "data_source_schemas"},
	} {
		t.Run(tc.kind+"_"+tc.name, func(t *testing.T) {
			args := []string{"show", tc.name}
			if tc.kind != "resource" {
				args = append(args, "--kind", tc.kind)
			}
			code, out := catalogCommand(t, catalogRoot, args...)
			var got struct {
				Name, Kind, Provider string
				Version              string `json:"provider_version"`
				Schema               json.RawMessage
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if code != 0 || got.Name != tc.name || got.Kind != tc.kind || got.Provider != address || got.Version != "2.4.29" {
				t.Fatalf("%d %s", code, out)
			}
			expected := provider.Resources[tc.name]
			if tc.kind == "data-source" {
				expected = provider.Data[tc.name]
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, expected); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Schema, compact.Bytes()) {
				t.Fatal("schema differs from pinned export")
			}
		})
	}
}
func TestCatalogShowErrors(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		code   int
		detail string
	}{
		{[]string{"show"}, 2, "name"}, {[]string{"show", "hcs_does_not_exist"}, 1, "hcs_does_not_exist"}, {[]string{"show", "hcs_vpc", "--kind", "unknown"}, 2, "kind"},
	} {
		code, out := catalogCommand(t, catalogRoot, tc.args...)
		if code != tc.code || !bytes.Contains(out, []byte(tc.detail)) {
			t.Fatalf("%v: %d %s", tc.args, code, out)
		}
	}
}
