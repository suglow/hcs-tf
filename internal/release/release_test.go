package release

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeReleaseFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"LICENSE":                                       "MIT License\nfixture project copyright\n",
		"THIRD_PARTY.md":                                "# Bundled third-party licenses\n",
		"skill/SKILL.md":                                "# fixture skill\n",
		"skill/references/spec-v1.md":                   "# fixture spec\n",
		"examples/spec-v1-vpc-subnet.json":              `{"schema_version":1}`,
		"dist/linux_amd64/hcs-tf":                       "fixture-cli",
		"dist/windows_amd64/hcs-tf.exe":                 "fixture-cli",
		"m0-poc/bundle/bin/linux_amd64/terraform":       "fixture-terraform",
		"m0-poc/bundle/bin/windows_amd64/terraform.exe": "fixture-terraform",
		"m0-poc/bundle/provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_linux_amd64.zip":   "fixture-provider",
		"m0-poc/bundle/provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_windows_amd64.zip": "fixture-provider",
		"m0-poc/bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz":                                                  "fixture-source",
		"m0-poc/bundle/catalog/providers-schema.json":                                                                         "{}",
		"m0-poc/bundle/licenses/terraform-linux_amd64-LICENSE.txt":                                                            "terraform-license",
		"m0-poc/bundle/licenses/terraform-windows_amd64-LICENSE.txt":                                                          "terraform-license",
		"m0-poc/bundle/licenses/hcs-LICENSE":                                                                                  "provider-license",
		"m0-poc/bundle/licenses/hcs-sdk-APACHE-LICENSE.txt":                                                                   "sdk-license",
		"m0-poc/bundle/licenses/third-party/THIRD_PARTY_NOTICES.md":                                                           "# third-party notices\n",
		"m0-poc/bundle/licenses/third-party/sbom.json":                                                                        `{"schema_version":1}`,
		"m0-poc/manifests/sources.json":                                                                                       `{"terraform_version":"1.17.1","hcs_provider_version":"2.4.29"}`,
		"m0-poc/manifests/provider-lock.hcl":                                                                                  "provider \"registry.terraform.io/huaweicloud/hcs\" {}\n",
		"m0-poc/manifests/runtime.sha256":                                                                                     "hash  bin/linux_amd64/terraform\nother  bin/windows_amd64/terraform.exe\nprovider  provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_linux_amd64.zip\n",
		"m0-poc/manifests/upstream/terraform_1.17.1_SHA256SUMS":                                                               "fixture-terraform-checksums\n",
		"m0-poc/manifests/upstream/terraform_1.17.1_SHA256SUMS.sig":                                                           "fixture-terraform-signature\n",
		"m0-poc/manifests/upstream/terraform-provider-hcs_2.4.29_SHA256SUMS":                                                  "fixture-provider-checksums\n",
		"m0-poc/manifests/upstream/terraform-provider-hcs_2.4.29_SHA256SUMS.sig":                                              "fixture-provider-signature\n",
		"m0-poc/manifests/upstream/hashicorp-public-key.asc":                                                                  "fixture-hashicorp-key\n",
		"m0-poc/manifests/upstream/huaweicloud-public-key.asc":                                                                "fixture-huaweicloud-key\n",
		"m0-poc/reports/license-report.md":                                                                                    "# licenses\n",
		"m0-poc/reports/compatibility-report.md":                                                                              "# compatibility\n",
		"m0-poc/reports/upstream-signatures.md":                                                                               "# upstream signatures\n",
	}
	for name, contents := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(
		filepath.Join(root, "dist", "linux_amd64", "hcs-tf"),
		minimalELFAMD64(),
		0600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(root, "dist", "windows_amd64", "hcs-tf.exe"),
		minimalPEAMD64(),
		0600,
	); err != nil {
		t.Fatal(err)
	}
	terraformHash, err := fileSHA256(filepath.Join(root, "m0-poc", "bundle", "bin", "linux_amd64", "terraform"))
	if err != nil {
		t.Fatal(err)
	}
	windowsTerraformHash, err := fileSHA256(filepath.Join(root, "m0-poc", "bundle", "bin", "windows_amd64", "terraform.exe"))
	if err != nil {
		t.Fatal(err)
	}
	providerHash, err := fileSHA256(filepath.Join(root, "m0-poc", "bundle", "provider-mirror", "registry.terraform.io", "huaweicloud", "hcs", "terraform-provider-hcs_2.4.29_linux_amd64.zip"))
	if err != nil {
		t.Fatal(err)
	}
	windowsProviderHash, err := fileSHA256(filepath.Join(root, "m0-poc", "bundle", "provider-mirror", "registry.terraform.io", "huaweicloud", "hcs", "terraform-provider-hcs_2.4.29_windows_amd64.zip"))
	if err != nil {
		t.Fatal(err)
	}
	runtimeData := terraformHash + "  bin/linux_amd64/terraform\n" +
		windowsTerraformHash + "  bin/windows_amd64/terraform.exe\n" +
		providerHash + "  provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_linux_amd64.zip\n" +
		windowsProviderHash + "  provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_windows_amd64.zip\n"
	if err := os.WriteFile(filepath.Join(root, "m0-poc", "manifests", "runtime.sha256"), []byte(runtimeData), 0600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestReleaseShowsThirdPartyNoticeAtArchiveRoot(t *testing.T) {
	workspace := writeReleaseFixture(t)
	for _, platform := range []string{"windows_amd64", "linux_amd64"} {
		t.Run(platform, func(t *testing.T) {
			result, err := Build(Options{
				Workspace: workspace,
				OutputDir: t.TempDir(),
				Platform:  platform,
				Version:   "0.1.0-test",
			})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(result.Manifest.Notices, "THIRD_PARTY.md") {
				t.Error("release manifest does not list the recipient's third-party notice")
			}
			archives := []string{result.Archive}
			if platform == "linux_amd64" {
				archives = append(archives, strings.TrimSuffix(result.Archive, ".zip")+".tar.gz")
			}
			for _, path := range archives {
				if !readArchiveInventory(t, path).Members["THIRD_PARTY.md"] {
					t.Errorf("%s has no third-party notice at the archive root", path)
				}
			}
		})
	}
}

func TestReleaseIncludesProjectMITLicenseReferencedBySBOM(t *testing.T) {
	workspace := writeReleaseFixture(t)
	sbom := `{"packages":[{"name":"hcs-tf","licenseDeclared":"MIT","licenseConcluded":"MIT","externalRefs":[{"referenceType":"license-file","referenceLocator":"LICENSE"}]}]}`
	if err := os.WriteFile(filepath.Join(workspace, "m0-poc", filepath.FromSlash(sbomArchivePath)), []byte(sbom), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := Build(Options{
		Workspace: workspace,
		OutputDir: t.TempDir(),
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	digest, err := fileSHA256(filepath.Join(workspace, "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(result.Manifest.Notices, "LICENSE") || result.Manifest.Files["LICENSE"] != digest {
		t.Fatalf("manifest does not identify the project license: %v", result.Manifest.Notices)
	}
	for _, archive := range []string{result.Archive, strings.TrimSuffix(result.Archive, ".zip") + ".tar.gz"} {
		audit := auditArchiveSBOM(t, archive, filepath.Join(workspace, "m0-poc"))
		if audit.Resolved != 1 || len(audit.Problems) != 0 {
			t.Fatalf("%s: unresolved project MIT license: %+v", archive, audit)
		}
	}
}

func writeFixtureSBOM(t *testing.T, workspace, locator string) {
	t.Helper()
	document := map[string]any{
		"spdxVersion": "SPDX-2.3",
		"packages": []any{
			map[string]any{
				"name": "example",
				"externalRefs": []any{
					map[string]any{
						"referenceType":    "license-file",
						"referenceLocator": locator,
					},
				},
			},
		},
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(workspace, "m0-poc", "bundle", "licenses", "third-party", "sbom.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	licensePath := filepath.Join(workspace, "m0-poc", "bundle", "licenses", "third-party", "components", "example", "LICENSE")
	if err = os.MkdirAll(filepath.Dir(licensePath), 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(licensePath, []byte("fixture license\n"), 0600); err != nil {
		t.Fatal(err)
	}
}

type archiveInventory struct {
	Members  map[string]bool
	Evidence map[string][]byte
}

func readArchiveInventory(t *testing.T, archivePath string) archiveInventory {
	t.Helper()
	inventory := archiveInventory{
		Members:  map[string]bool{},
		Evidence: map[string][]byte{},
	}
	add := func(name, memberType string, data []byte) {
		if memberType != "file" {
			return
		}
		if inventory.Members[name] {
			t.Fatalf("archive contains duplicate member %s", name)
		}
		inventory.Members[name] = true
		if name == projectLicensePath || name == sbomArchivePath || strings.HasPrefix(name, "bundle/licenses/third-party/") {
			inventory.Evidence[name] = append([]byte(nil), data...)
		}
	}
	switch {
	case strings.HasSuffix(archivePath, ".zip"):
		archive, err := zip.OpenReader(archivePath)
		if err != nil {
			t.Fatal(err)
		}
		defer archive.Close()
		for _, entry := range archive.File {
			if !entry.FileInfo().Mode().IsRegular() {
				continue
			}
			reader, err := entry.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(reader)
			reader.Close()
			if err != nil {
				t.Fatal(err)
			}
			add(entry.Name, "file", data)
		}
	case strings.HasSuffix(archivePath, ".tar.gz"):
		file, err := os.Open(archivePath)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		gzipReader, err := gzip.NewReader(file)
		if err != nil {
			t.Fatal(err)
		}
		defer gzipReader.Close()
		reader := tar.NewReader(gzipReader)
		for {
			header, err := reader.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if header.Typeflag != tar.TypeReg {
				continue
			}
			data, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			add(header.Name, "file", data)
		}
	default:
		t.Fatalf("unsupported archive %s", archivePath)
	}
	return inventory
}

type sbomAudit struct {
	References int
	Resolved   int
	Problems   []string
}

func auditArchiveSBOM(t *testing.T, archivePath, sourceRoot string) sbomAudit {
	t.Helper()
	inventory := readArchiveInventory(t, archivePath)
	data, ok := inventory.Evidence[sbomArchivePath]
	if !ok {
		t.Fatalf("%s is missing %s", archivePath, sbomArchivePath)
	}
	var document struct {
		Packages []struct {
			Name         string `json:"name"`
			ExternalRefs []struct {
				Type    string `json:"referenceType"`
				Locator string `json:"referenceLocator"`
			} `json:"externalRefs"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	var result sbomAudit
	for _, component := range document.Packages {
		for _, reference := range component.ExternalRefs {
			if reference.Type != "license-file" {
				continue
			}
			result.References++
			locator := reference.Locator
			if locator == "" || strings.Contains(locator, "\\") || path.IsAbs(locator) ||
				path.Clean(locator) != locator || locator == ".." || strings.HasPrefix(locator, "../") {
				result.Problems = append(result.Problems, component.Name+" has unsafe locator "+locator)
				continue
			}
			archiveData, exists := inventory.Evidence[locator]
			if !exists {
				result.Problems = append(result.Problems, component.Name+" has unresolved "+locator)
				continue
			}
			if sourceRoot != "" {
				sourceData, err := os.ReadFile(licenseSourcePath(sourceRoot, locator))
				if err != nil {
					result.Problems = append(result.Problems, component.Name+" has no audited source for "+locator+": "+err.Error())
					continue
				}
				if !bytes.Equal(archiveData, sourceData) {
					result.Problems = append(result.Problems, component.Name+" has mismatched bytes for "+locator)
					continue
				}
			}
			result.Resolved++
		}
	}
	return result
}

func licenseSourcePath(sourceRoot, locator string) string {
	if locator == projectLicensePath {
		return filepath.Join(filepath.Dir(sourceRoot), projectLicensePath)
	}
	return filepath.Join(sourceRoot, filepath.FromSlash(locator))
}

func TestBuildRejectsSBOMLicenseReferenceOutsideArchive(t *testing.T) {
	workspace := writeReleaseFixture(t)
	writeFixtureSBOM(t, workspace, "m0-poc/bundle/licenses/third-party/components/example/LICENSE")
	_, err := Build(Options{
		Workspace: workspace,
		OutputDir: filepath.Join(t.TempDir(), "release"),
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err == nil || !strings.Contains(err.Error(), "license-file") ||
		!strings.Contains(err.Error(), "m0-poc/bundle/licenses") {
		t.Fatalf("expected an archive-local SBOM reference error, got %v", err)
	}
}

func TestBuildRejectsSBOMLicenseReferenceOutsideLicenseEvidence(t *testing.T) {
	workspace := writeReleaseFixture(t)
	writeFixtureSBOM(t, workspace, "SKILL.md")
	_, err := Build(Options{
		Workspace: workspace,
		OutputDir: filepath.Join(t.TempDir(), "release"),
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err == nil || !strings.Contains(err.Error(), "license-file") ||
		!strings.Contains(err.Error(), "bundle/licenses/") {
		t.Fatalf("expected a license evidence directory error, got %v", err)
	}
}

func TestValidateSBOMLicenseReferencesRejectsDuplicateArchiveTargets(t *testing.T) {
	err := validateSBOMLicenseReferences([]archiveFile{
		{target: "bundle/licenses/third-party/first", data: []byte("first")},
		{target: "bundle/licenses/third-party/first", data: []byte("second")},
	})
	if err == nil || !strings.Contains(err.Error(), "duplicate target") {
		t.Fatalf("expected duplicate archive target error, got %v", err)
	}
}

func TestBuiltArchivesResolveEverySBOMLicenseFile(t *testing.T) {
	workspace := writeReleaseFixture(t)
	writeFixtureSBOM(t, workspace, "bundle/licenses/third-party/components/example/LICENSE")
	for _, platform := range []string{"windows_amd64", "linux_amd64"} {
		result, err := Build(Options{
			Workspace: workspace,
			OutputDir: filepath.Join(t.TempDir(), platform),
			Platform:  platform,
			Version:   "0.1.0-test",
		})
		if err != nil {
			t.Fatal(err)
		}
		archives := []string{result.Archive}
		if platform == "linux_amd64" {
			archives = append(archives, strings.TrimSuffix(result.Archive, ".zip")+".tar.gz")
		}
		for _, archive := range archives {
			audit := auditArchiveSBOM(t, archive, filepath.Join(workspace, "m0-poc"))
			if audit.References != 1 || audit.Resolved != 1 || len(audit.Problems) != 0 {
				t.Fatalf("%s: references=%d resolved=%d problems=%v", archive, audit.References, audit.Resolved, audit.Problems)
			}
		}
	}
}

func TestExistingReleaseArchivesResolveEverySBOMLicenseFile(t *testing.T) {
	directory := os.Getenv("HCS_TF_TEST_RELEASE_DIR")
	if directory == "" {
		t.Skip("set HCS_TF_TEST_RELEASE_DIR to verify built release archives")
	}
	var archives []string
	for _, pattern := range []string{"*_windows_amd64.zip", "*_linux_amd64.zip", "*_linux_amd64.tar.gz"} {
		matches, err := filepath.Glob(filepath.Join(directory, pattern))
		if err != nil {
			t.Fatal(err)
		}
		if len(matches) != 1 {
			t.Fatalf("%s matched %d archives for %s", directory, len(matches), pattern)
		}
		archives = append(archives, matches[0])
	}
	for _, archive := range archives {
		audit := auditArchiveSBOM(t, archive, filepath.Join("..", "..", "m0-poc"))
		if audit.References != 388 || audit.Resolved != 388 || len(audit.Problems) != 0 {
			limit := len(audit.Problems)
			if limit > 5 {
				limit = 5
			}
			t.Errorf("%s: references=%d resolved=%d problems=%d first=%v", archive, audit.References, audit.Resolved, len(audit.Problems), audit.Problems[:limit])
		}
	}
}

func TestBuildCreatesSelfContainedPlatformArchive(t *testing.T) {
	workspace := writeReleaseFixture(t)
	output := filepath.Join(t.TempDir(), "release")
	result, err := Build(Options{
		Workspace: workspace,
		OutputDir: output,
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Archive != filepath.Join(output, "hcs-terraform_0.1.0-test_linux_amd64.zip") {
		t.Fatalf("archive path %q", result.Archive)
	}
	archive, err := zip.OpenReader(result.Archive)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	var names []string
	for _, entry := range archive.File {
		names = append(names, entry.Name)
	}
	slices.Sort(names)
	for _, required := range []string{
		"SKILL.md",
		"references/spec-v1.md",
		"examples/spec-v1-vpc-subnet.json",
		"bin/linux_amd64/hcs-tf",
		"bundle/bin/linux_amd64/terraform",
		"bundle/provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_linux_amd64.zip",
		"bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz",
		"bundle/catalog/providers-schema.json",
		"bundle/licenses/hcs-LICENSE",
		"manifests/sources.json",
		"manifests/provider-lock.hcl",
		"reports/license-report.md",
		"release.json",
	} {
		index := slices.Index(names, required)
		if index < 0 {
			t.Fatalf("archive is missing %s: %v", required, names)
		}
		if required == "bin/linux_amd64/hcs-tf" && archive.File[index].Mode()&0111 == 0 {
			t.Fatalf("CLI is not executable: %v", archive.File[index].Mode())
		}
	}
	if slices.Contains(names, "bin/windows_amd64/hcs-tf.exe") {
		t.Fatalf("archive contains another platform CLI: %v", names)
	}

	manifestEntry := archive.File[slices.Index(names, "release.json")]
	reader, err := manifestEntry.Open()
	if err != nil {
		t.Fatal(err)
	}
	manifestData, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()
	var manifest Manifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != "0.1.0-test" || manifest.Platform != "linux_amd64" ||
		manifest.TerraformVersion != "1.17.1" || manifest.ProviderVersion != "2.4.29" {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}

	expectedHash, err := fileSHA256(result.Archive)
	if err != nil {
		t.Fatal(err)
	}
	sidecar, err := os.ReadFile(result.Archive + ".sha256")
	if err != nil {
		t.Fatal(err)
	}
	if string(sidecar) != expectedHash+"  "+filepath.Base(result.Archive)+"\n" {
		t.Fatalf("invalid sidecar: %s", sidecar)
	}
}

func TestBuildIsByteReproducible(t *testing.T) {
	workspace := writeReleaseFixture(t)
	var hashes []string
	for _, directory := range []string{"first", "second"} {
		result, err := Build(Options{
			Workspace: workspace,
			OutputDir: filepath.Join(t.TempDir(), directory),
			Platform:  "linux_amd64",
			Version:   "0.1.0-test",
		})
		if err != nil {
			t.Fatal(err)
		}
		hash, err := fileSHA256(result.Archive)
		if err != nil {
			t.Fatal(err)
		}
		hashes = append(hashes, hash)
	}
	if hashes[0] != hashes[1] {
		t.Fatalf("archives differ: %s != %s", hashes[0], hashes[1])
	}
}

func TestBuildPackagesUpstreamSignatureEvidence(t *testing.T) {
	workspace := writeReleaseFixture(t)
	result, err := Build(Options{
		Workspace: workspace,
		OutputDir: filepath.Join(t.TempDir(), "release"),
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.OpenReader(result.Archive)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	names := make(map[string]bool, len(archive.File))
	for _, entry := range archive.File {
		names[entry.Name] = true
	}
	for _, required := range []string{
		"manifests/upstream/terraform_1.17.1_SHA256SUMS",
		"manifests/upstream/terraform_1.17.1_SHA256SUMS.sig",
		"manifests/upstream/terraform-provider-hcs_2.4.29_SHA256SUMS",
		"manifests/upstream/terraform-provider-hcs_2.4.29_SHA256SUMS.sig",
		"manifests/upstream/hashicorp-public-key.asc",
		"manifests/upstream/huaweicloud-public-key.asc",
		"reports/upstream-signatures.md",
	} {
		if !names[required] {
			t.Errorf("archive is missing upstream signature evidence %s", required)
		}
	}
}

func TestBuildPackagesThirdPartyLicenseEvidence(t *testing.T) {
	workspace := writeReleaseFixture(t)
	result, err := Build(Options{
		Workspace: workspace,
		OutputDir: filepath.Join(t.TempDir(), "release"),
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.OpenReader(result.Archive)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	names := make(map[string]bool, len(archive.File))
	for _, entry := range archive.File {
		names[entry.Name] = true
	}
	for _, required := range []string{
		"bundle/licenses/third-party/THIRD_PARTY_NOTICES.md",
		"bundle/licenses/third-party/sbom.json",
	} {
		if !names[required] {
			t.Errorf("archive is missing third-party license evidence %s", required)
		}
	}
	if !slices.Contains(result.Manifest.Notices, "bundle/licenses/third-party/THIRD_PARTY_NOTICES.md") {
		t.Errorf("manifest notices do not reference third-party license evidence: %v", result.Manifest.Notices)
	}
}

func TestRepositoryThirdPartyEvidenceCoversBothBundledRuntimes(t *testing.T) {
	sourceRoot := filepath.Join("..", "..", "m0-poc")
	evidenceRoot := filepath.Join(sourceRoot, "bundle", "licenses", "third-party")
	sbomData, err := os.ReadFile(filepath.Join(evidenceRoot, "sbom.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sbom struct {
		SPDXVersion string `json:"spdxVersion"`
		DataLicense string `json:"dataLicense"`
		Packages    []struct {
			Name            string `json:"name"`
			Version         string `json:"versionInfo"`
			LicenseDeclared string `json:"licenseDeclared"`
			ExternalRefs    []struct {
				ReferenceType string `json:"referenceType"`
				Locator       string `json:"referenceLocator"`
			} `json:"externalRefs"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(sbomData, &sbom); err != nil {
		t.Fatal(err)
	}
	if sbom.SPDXVersion != "SPDX-2.3" || sbom.DataLicense != "CC0-1.0" {
		t.Fatalf("unexpected SPDX document header: %q %q", sbom.SPDXVersion, sbom.DataLicense)
	}
	type componentKey struct {
		name    string
		version string
	}
	components := make(map[componentKey]string, len(sbom.Packages))
	for _, component := range sbom.Packages {
		components[componentKey{name: component.Name, version: component.Version}] = component.LicenseDeclared
		for _, reference := range component.ExternalRefs {
			if reference.ReferenceType != "license-file" {
				continue
			}
			if strings.HasPrefix(reference.Locator, "m0-poc/") {
				t.Errorf("%s license file uses a source-tree locator instead of an archive-relative path: %s", component.Name, reference.Locator)
				continue
			}
			evidencePath := licenseSourcePath(sourceRoot, reference.Locator)
			info, err := os.Stat(evidencePath)
			if err != nil {
				t.Errorf("%s license file %s: %v", component.Name, reference.Locator, err)
				continue
			}
			if !info.Mode().IsRegular() {
				t.Errorf("%s license evidence is not a regular file: %s", component.Name, reference.Locator)
			}
		}
	}
	for _, required := range []componentKey{
		{name: "hcs-tf"},
		{name: "github.com/hashicorp/terraform", version: "1.17.1"},
		{name: "github.com/huaweicloud/terraform-provider-hcs", version: "2.4.29"},
		{name: "golang.org/stdlib", version: "go1.26.10"},
		{name: "golang.org/stdlib", version: "go1.27.4"},
		{name: "github.com/prometheus/procfs", version: "v0.21.1"},
		{name: "github.com/Microsoft/go-winio", version: "v0.6.2"},
		{name: "golang.org/x/sys", version: "v0.13.0"},
	} {
		if _, exists := components[required]; !exists {
			t.Errorf("SBOM is missing required component %s@%s", required.name, required.version)
		}
	}
	if len(sbom.Packages) < 300 {
		t.Errorf("SBOM contains only %d components, expected the complete audited dependency graph", len(sbom.Packages))
	}
	if got := components[componentKey{name: "hcs-tf"}]; got != "MIT" {
		t.Errorf("hcs-tf declares %q, want MIT", got)
	}
	for _, packageURL := range []string{
		"pkg:golang/github.com/hashicorp/terraform@1.17.1",
		"pkg:golang/github.com/huaweicloud/terraform-provider-hcs@2.4.29",
		"pkg:golang/github.com/prometheus/procfs@v0.21.1",
		"pkg:golang/github.com/Microsoft/go-winio@v0.6.2",
	} {
		found := false
		for _, component := range sbom.Packages {
			for _, reference := range component.ExternalRefs {
				if reference.ReferenceType == "purl" && reference.Locator == packageURL {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("SBOM is missing package reference %s", packageURL)
		}
	}
}

func TestReleaseAcceptanceDocumentsRecordFinalCandidateEvidence(t *testing.T) {
	root := filepath.Join("..", "..")
	documents := []struct {
		path     string
		required []string
	}{
		{
			path: "docs/development.md",
			required: []string{
				"0.1.0-m4l",
				"ba88085",
				"0c08ffe332c9a5a87f0d3ae1905f1500c5144d34abb5a012b0491b41f68a00cc",
				"9770a68e10fe7a1ea3dce93143399ffe9662838370f4796a0343795aeffa108f",
				"3ef7dd3d010cfc7f45f419bfc7eb77828b2c4c8b48637aedf9bf9745c29880d2",
				"417 个条目",
				"416 个载荷文件",
				"388 个许可证或声明文件",
				"388 条 `license-file` 引用",
				"文本与 Mermaid 架构图",
				"fedaaea0e11783a6233e0c7bfbaf729c",
				"1e4f700932488c4012c86e989e76dc08",
				"a1487b0556e1d4297f3ad9074b621ff1",
				"236a66154b04096476e19c3f99b9dc33",
				"`0.1.0-m4j` 保留为上一候选历史基线",
				"早期 m4f Agent 验收",
			},
		},
		{
			path: "reports/release-candidate.md",
			required: []string{
				"0.1.0-m4l",
				"ba88085",
				"0c08ffe332c9a5a87f0d3ae1905f1500c5144d34abb5a012b0491b41f68a00cc",
				"9770a68e10fe7a1ea3dce93143399ffe9662838370f4796a0343795aeffa108f",
				"3ef7dd3d010cfc7f45f419bfc7eb77828b2c4c8b48637aedf9bf9745c29880d2",
				"61504687",
				"60133116",
				"57194106",
				"417 个条目",
				"416 个载荷文件",
				"312 个 SPDX 软件包",
				"332 条依赖关系",
				"388 个许可证或声明文件",
				"文本与 Mermaid 架构图",
				"fedaaea0e11783a6233e0c7bfbaf729c",
				"1e4f700932488c4012c86e989e76dc08",
				"a1487b0556e1d4297f3ad9074b621ff1",
				"236a66154b04096476e19c3f99b9dc33",
				"两轮可修复",
				"三轮持续失败",
				"repeated_diagnostic_without_meaningful_change",
				"round_limit_reached",
				"每轮 validation report",
				"network_interfaces=1 external_routes=0",
				"早期 m4f Agent 验收",
				"`0.1.0-m4j` 历史基线",
				"项目许可证",
			},
		},
		{
			path: "reports/linux-runtime-acceptance.md",
			required: []string{
				"0.1.0-m4l",
				"9770a68e10fe7a1ea3dce93143399ffe9662838370f4796a0343795aeffa108f",
				"3ef7dd3d010cfc7f45f419bfc7eb77828b2c4c8b48637aedf9bf9745c29880d2",
				"57194106",
				"417 个条目",
				"416 个载荷文件",
				"network_interfaces=1 external_routes=0",
				"PATH=/nonexistent",
				"a1487b0556e1d4297f3ad9074b621ff1",
				"236a66154b04096476e19c3f99b9dc33",
				"/tmp/hcs-tf-m4l-acceptance.SXDPhQ",
				"zip_tar_files_identical=true",
				"每轮 validation report",
			},
		},
		{
			path: "m0-poc/README.md",
			required: []string{
				"third-party/THIRD_PARTY_NOTICES.md",
				"third-party/sbom.json",
				"项目许可证",
			},
		},
	}
	for _, document := range documents {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(document.path)))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if strings.Contains(text, "0.1.0-m4h") {
			t.Errorf("%s still references the superseded m4h candidate", document.path)
		}
		for _, required := range document.required {
			if !strings.Contains(text, required) {
				t.Errorf("%s is missing release evidence %q", document.path, required)
			}
		}
	}
}

func TestBuildCreatesLinuxTarballWithExecutableModes(t *testing.T) {
	workspace := writeReleaseFixture(t)
	result, err := Build(Options{
		Workspace: workspace,
		OutputDir: filepath.Join(t.TempDir(), "release"),
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	tarballPath := strings.TrimSuffix(result.Archive, ".zip") + ".tar.gz"
	file, err := os.Open(tarballPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer compressed.Close()
	entries := map[string]os.FileMode{}
	reader := tar.NewReader(compressed)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		entries[header.Name] = os.FileMode(header.Mode)
	}
	for _, required := range []string{
		"SKILL.md",
		"bin/linux_amd64/hcs-tf",
		"bundle/bin/linux_amd64/terraform",
		"bundle/provider-mirror/registry.terraform.io/huaweicloud/hcs/terraform-provider-hcs_2.4.29_linux_amd64.zip",
		"release.json",
	} {
		if _, exists := entries[required]; !exists {
			t.Errorf("tarball is missing %s", required)
		}
	}
	for _, executable := range []string{
		"bin/linux_amd64/hcs-tf",
		"bundle/bin/linux_amd64/terraform",
	} {
		if entries[executable]&0111 == 0 {
			t.Errorf("%s is not executable: %v", executable, entries[executable])
		}
	}
	expectedHash, err := fileSHA256(tarballPath)
	if err != nil {
		t.Fatal(err)
	}
	sidecar, err := os.ReadFile(tarballPath + ".sha256")
	if err != nil {
		t.Fatal(err)
	}
	if string(sidecar) != expectedHash+"  "+filepath.Base(tarballPath)+"\n" {
		t.Fatalf("invalid tarball sidecar: %s", sidecar)
	}
}

func TestBuildRejectsRuntimeChecksumMismatchBeforeOutput(t *testing.T) {
	workspace := writeReleaseFixture(t)
	provider := filepath.Join(
		workspace,
		"m0-poc",
		"bundle",
		"provider-mirror",
		"registry.terraform.io",
		"huaweicloud",
		"hcs",
		"terraform-provider-hcs_2.4.29_linux_amd64.zip",
	)
	if err := os.WriteFile(provider, []byte("tampered-provider"), 0600); err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	_, err := Build(Options{
		Workspace: workspace,
		OutputDir: output,
		Platform:  "linux_amd64",
		Version:   "0.1.0-test",
	})
	if err == nil || !strings.Contains(err.Error(), "SHA256 mismatch") {
		t.Fatalf("expected checksum error, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(output, "hcs-terraform_0.1.0-test_linux_amd64.zip")); !os.IsNotExist(statErr) {
		t.Fatalf("checksum failure left an archive: %v", statErr)
	}
}

func TestBuildRejectsCLIForWrongTargetPlatform(t *testing.T) {
	tests := []struct {
		name, platform, cliPath string
		contents                []byte
		want                    string
	}{
		{
			name:     "Windows CLI in Linux package",
			platform: "linux_amd64",
			cliPath:  filepath.Join("dist", "linux_amd64", "hcs-tf"),
			contents: []byte("MZ"),
			want:     "Linux AMD64 executable",
		},
		{
			name:     "Linux CLI in Windows package",
			platform: "windows_amd64",
			cliPath:  filepath.Join("dist", "windows_amd64", "hcs-tf.exe"),
			contents: minimalELFAMD64(),
			want:     "Windows AMD64 executable",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			workspace := writeReleaseFixture(t)
			if err := os.WriteFile(filepath.Join(workspace, tc.cliPath), tc.contents, 0600); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(t.TempDir(), "release")
			_, err := Build(Options{
				Workspace: workspace,
				OutputDir: output,
				Platform:  tc.platform,
				Version:   "0.1.0-test",
			})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected CLI target error containing %q, got %v", tc.want, err)
			}
			if _, statErr := os.Stat(filepath.Join(output, "hcs-terraform_0.1.0-test_"+tc.platform+".zip")); !os.IsNotExist(statErr) {
				t.Fatalf("CLI target failure left an archive: %v", statErr)
			}
		})
	}
}

func minimalELFAMD64() []byte {
	header := make([]byte, 64)
	copy(header, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(header[16:18], 2)
	binary.LittleEndian.PutUint16(header[18:20], 62)
	return header
}

func minimalPEAMD64() []byte {
	header := make([]byte, 0x48)
	copy(header, []byte{'M', 'Z'})
	binary.LittleEndian.PutUint32(header[0x3c:0x40], 0x40)
	copy(header[0x40:], []byte{'P', 'E', 0, 0})
	binary.LittleEndian.PutUint16(header[0x44:0x46], 0x8664)
	return header
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
