// Package catalog reads the HCS schema exported during bundle verification.
package catalog

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

const (
	Address      = "registry.terraform.io/huaweicloud/hcs"
	Version      = "2.4.29"
	schemaDigest = "6e2f81d80749589791e95b9f0fd7633a43c7179bf7d32669a344a871a0631b98"
)

type Catalog struct {
	Resources   map[string]json.RawMessage `json:"resource_schemas"`
	DataSources map[string]json.RawMessage `json:"data_source_schemas"`
}

func Load(root string) (Catalog, error) {
	var empty Catalog
	manifest, err := os.ReadFile(filepath.Join(root, "manifests", "sources.json"))
	if err != nil {
		return empty, err
	}
	var versions struct {
		Provider  string `json:"hcs_provider_version"`
		Terraform string `json:"terraform_version"`
	}
	if err = json.Unmarshal(manifest, &versions); err != nil {
		return empty, fmt.Errorf("bundle manifest: %w", err)
	}
	if versions.Provider != Version || versions.Terraform != "1.17.1" {
		return empty, fmt.Errorf("unsupported catalog versions: HCS %q, Terraform %q (expected %s and 1.17.1)", versions.Provider, versions.Terraform, Version)
	}
	raw, err := os.ReadFile(filepath.Join(root, "bundle", "catalog", "providers-schema.json"))
	if err != nil {
		return empty, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != schemaDigest {
		return empty, fmt.Errorf("HCS %s catalog SHA256 mismatch", Version)
	}
	var exported struct {
		Providers map[string]Catalog `json:"provider_schemas"`
	}
	if err = json.Unmarshal(raw, &exported); err != nil {
		return empty, err
	}
	return exported.Providers[Address], nil
}

type Listing struct {
	Provider    string   `json:"provider"`
	Version     string   `json:"provider_version"`
	Resources   []string `json:"resources"`
	DataSources []string `json:"data_sources"`
}

func (c Catalog) List() Listing {
	return Listing{Address, Version, slices.Sorted(maps.Keys(c.Resources)), slices.Sorted(maps.Keys(c.DataSources))}
}

type Entry struct {
	Provider string          `json:"provider"`
	Version  string          `json:"provider_version"`
	Name     string          `json:"name"`
	Kind     string          `json:"kind"`
	Schema   json.RawMessage `json:"schema"`
	Sources  Sources         `json:"sources"`
	Notes    []Note          `json:"notes,omitempty"`
}

func (c Catalog) Show(name, kind string) (Entry, error) {
	entries := c.Resources
	if kind == "data-source" {
		entries = c.DataSources
	}
	schema, ok := entries[name]
	if !ok {
		return Entry{}, fmt.Errorf("unknown HCS %s %q in %s", kind, name, Version)
	}
	sources, notes := sourcesFor(name, kind)
	return Entry{Provider: Address, Version: Version, Name: name, Kind: kind, Schema: schema, Sources: sources, Notes: notes}, nil
}
