package main

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type sourceInfo struct{ Schema, Archive, Documentation, Implementation string }

func TestCatalogProvenance(t *testing.T) {
	code, out := catalogCommand(t, catalogRoot, "show", "hcs_vpc_subnet")
	var entry struct {
		Sources sourceInfo
		Notes   []struct{ Field, Text, Source string }
	}
	if err := json.Unmarshal(out, &entry); err != nil {
		t.Fatal(err)
	}
	if code != 0 || entry.Sources.Schema != "bundle/catalog/providers-schema.json#/provider_schemas/registry.terraform.io~1huaweicloud~1hcs/resource_schemas/hcs_vpc_subnet" || !strings.HasSuffix(entry.Sources.Documentation, "/docs/resources/vpc_subnet.md") {
		t.Fatalf("unexpected sources %+v", entry.Sources)
	}
	for _, n := range entry.Notes {
		if n.Field == "cidr" && n.Source == entry.Sources.Documentation && n.Text != "" {
			return
		}
	}
	t.Fatal("missing sourced subnet CIDR constraint")
}
func TestCatalogReportsRuleActionPortConflict(t *testing.T) {
	code, raw := catalogCommand(t, catalogRoot, "show", "hcs_networking_secgroup_rule")
	var entry struct {
		Sources sourceInfo
		Notes   []struct{ Field, Text, Source string }
	}
	if err := json.Unmarshal(raw, &entry); err != nil || code != 0 {
		t.Fatalf("catalog exit %d: %s (%v)", code, raw, err)
	}
	for _, note := range entry.Notes {
		if note.Field == "action" && strings.Contains(note.Text, "port_range_min") &&
			strings.Contains(note.Text, "port_range_max") && strings.Contains(note.Text, "Conflicts") &&
			note.Source == entry.Sources.Documentation && strings.HasSuffix(note.Source, "/docs/resources/networking_secgroup_rule.md") {
			return
		}
	}
	t.Fatalf("missing sourced action/port conflict: %+v", entry.Notes)
}

func TestCatalogReferencesResolveInSourceArchive(t *testing.T) {
	root := os.Getenv("HCS_TF_TEST_PACKAGE")
	if root == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to verify vendored source references")
	}
	const archive = "bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz"
	f, err := os.Open(filepath.Join(root, archive))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	members := map[string]bool{}
	for {
		hdr, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		members[hdr.Name] = hdr.Typeflag == tar.TypeReg
	}
	for _, name := range []string{"hcs_vpc", "hcs_vpc_subnet", "hcs_networking_secgroup", "hcs_networking_secgroup_rule", "hcs_ecs_compute_instance"} {
		for _, kind := range []string{"resource", "data-source"} {
			if kind == "data-source" && name == "hcs_networking_secgroup_rule" {
				continue
			}
			code, out := catalogCommand(t, root, "show", name, "--kind", kind)
			var entry struct{ Sources sourceInfo }
			if err := json.Unmarshal(out, &entry); err != nil {
				t.Fatal(err)
			}
			ref := entry.Sources
			if code != 0 || ref.Archive != archive || !members[ref.Documentation] || !members[ref.Implementation] {
				t.Fatalf("%s %s: unresolved %+v", kind, name, ref)
			}
		}
	}
}
