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
		"m0-poc/manifests/sources.json":                                                                                       `{"terraform_version":"1.17.1","hcs_provider_version":"2.4.29"}`,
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
