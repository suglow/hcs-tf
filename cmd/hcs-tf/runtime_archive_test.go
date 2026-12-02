package main

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstalledSkillStagesAndVerifiesArchivedTerraform(t *testing.T) {
	for _, tc := range []struct {
		name, archived string
		ok             bool
	}{
		{"verified", "trusted executable", true},
		{"changed", "modified executable", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			platform := runtime.GOOS + "_" + runtime.GOARCH
			name := "terraform"
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			bin := "bin/" + platform + "/" + name
			provider := "provider-mirror/" + address + "/terraform-provider-hcs_2.4.29_" + platform + ".zip"
			bundle := filepath.Join(root, "bundle")
			for _, rel := range []string{"manifests", "bundle/bin/" + platform, "bundle/provider-mirror/" + address} {
				if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0700); err != nil {
					t.Fatal(err)
				}
			}
			archive, err := os.Create(filepath.Join(bundle, filepath.FromSlash(bin)+".zip"))
			if err != nil {
				t.Fatal(err)
			}
			writer := zip.NewWriter(archive)
			entry, err := writer.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = entry.Write([]byte(tc.archived)); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			if err := archive.Close(); err != nil {
				t.Fatal(err)
			}
			plugin := []byte("fixed provider")
			if err := os.WriteFile(filepath.Join(bundle, filepath.FromSlash(provider)), plugin, 0600); err != nil {
				t.Fatal(err)
			}
			sums := fmt.Sprintf("%x  %s\n%x  %s\n", sha256.Sum256([]byte("trusted executable")), bin, sha256.Sum256(plugin), provider)
			if err := os.WriteFile(filepath.Join(root, "manifests", "runtime.sha256"), []byte(sums), 0600); err != nil {
				t.Fatal(err)
			}

			rt, err := loadRuntime(root)
			if err != nil {
				t.Fatalf("load archive-only Skill: %v", err)
			}
			work := t.TempDir()
			err = rt.configure(work)
			if !tc.ok {
				if err == nil || !strings.Contains(err.Error(), "SHA256 mismatch") {
					t.Fatalf("changed binary should fail the runtime check: %v", err)
				}
				return
			}
			if err != nil || rt.binary != filepath.Join(work, name) {
				t.Fatalf("expected a verified workspace copy, got %s (%v)", rt.binary, err)
			}
			staged, err := os.ReadFile(rt.binary)
			if err != nil || string(staged) != tc.archived {
				t.Fatalf("staged binary mismatch: %q (%v)", staged, err)
			}
			if _, err := os.Stat(filepath.Join(bundle, filepath.FromSlash(bin))); !os.IsNotExist(err) {
				t.Fatalf("installed Skill was modified: %v", err)
			}
		})
	}
}
