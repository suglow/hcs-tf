package release

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeReleaseFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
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
	evidenceRoot := filepath.Join("..", "..", "m0-poc", "bundle", "licenses", "third-party")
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
			evidencePath := filepath.Join("..", "..", reference.Locator)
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

func TestReleaseAcceptanceDocumentsRecordM4iEvidence(t *testing.T) {
	root := filepath.Join("..", "..")
	documents := []struct {
		path     string
		required []string
	}{
		{
			path: "README.md",
			required: []string{
				"0.1.0-m4i",
				"9871639283b96f2b5b89c8a191ea3c2e57d8d9df78f44a3a0949e3aaa9695bb1",
				"b17f51cd63203b1d2708b7e30057f8c03e4e8d161c18e705e87081e6fe762d58",
				"feb08cd5156b78ade8943fd759260288079b9db6ce02a28c03b77e84dbcbcda5",
				"415 个条目",
				"312 个",
			},
		},
		{
			path: "reports/release-candidate.md",
			required: []string{
				"0.1.0-m4i",
				"415 个条目",
				"414 个载荷文件",
				"312 个 SPDX 软件包",
				"332 条依赖关系",
				"388 个许可证或声明文件",
				"项目许可证",
			},
		},
		{
			path: "reports/linux-runtime-acceptance.md",
			required: []string{
				"0.1.0-m4i",
				"415 个条目",
				"network_interfaces=1 external_routes=0",
				"PATH=/nonexistent",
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
