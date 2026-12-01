// Package release assembles a platform-specific, self-contained Skill package.
package release

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	manifestSchemaVersion = 1
	sbomArchivePath       = "bundle/licenses/third-party/sbom.json"
	licenseEvidenceRoot   = "bundle/licenses/"
	projectLicensePath    = "LICENSE"
)

var safeVersionPattern = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]*$`)
var fixedArchiveTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

type Options struct {
	Workspace string
	OutputDir string
	Platform  string
	Version   string
}

type Result struct {
	Archive  string
	Manifest Manifest
}

type Manifest struct {
	SchemaVersion    int               `json:"schema_version"`
	Version          string            `json:"version"`
	Platform         string            `json:"platform"`
	CLI              string            `json:"cli"`
	TerraformVersion string            `json:"terraform_version"`
	Provider         string            `json:"provider"`
	ProviderVersion  string            `json:"provider_version"`
	Files            map[string]string `json:"files"`
	Notices          []string          `json:"notices"`
}

type sourceManifest struct {
	TerraformVersion string `json:"terraform_version"`
	ProviderVersion  string `json:"hcs_provider_version"`
}

type archiveFile struct {
	source string
	target string
	mode   os.FileMode
	data   []byte
}

func Build(options Options) (Result, error) {
	var result Result
	if options.Platform != "linux_amd64" && options.Platform != "windows_amd64" {
		return result, fmt.Errorf("unsupported platform %q", options.Platform)
	}
	if !safeVersionPattern.MatchString(options.Version) {
		return result, fmt.Errorf("invalid version %q", options.Version)
	}
	workspace, err := filepath.Abs(options.Workspace)
	if err != nil {
		return result, err
	}
	outputDir, err := filepath.Abs(options.OutputDir)
	if err != nil {
		return result, err
	}
	if err := os.MkdirAll(outputDir, 0700); err != nil {
		return result, err
	}
	archivePath := filepath.Join(outputDir, fmt.Sprintf("hcs-terraform_%s_%s.zip", options.Version, options.Platform))
	if _, err := os.Lstat(archivePath); err == nil {
		return result, fmt.Errorf("release archive already exists: %s", archivePath)
	} else if !os.IsNotExist(err) {
		return result, err
	}
	tarballPath := ""
	if options.Platform == "linux_amd64" {
		tarballPath = strings.TrimSuffix(archivePath, ".zip") + ".tar.gz"
		if _, err := os.Lstat(tarballPath); err == nil {
			return result, fmt.Errorf("release archive already exists: %s", tarballPath)
		} else if !os.IsNotExist(err) {
			return result, err
		}
	}

	versions, err := readVersions(filepath.Join(workspace, "m0-poc", "manifests", "sources.json"))
	if err != nil {
		return result, err
	}
	files, err := collectFiles(workspace, options.Platform, versions)
	if err != nil {
		return result, err
	}
	if err := validateSBOMLicenseReferences(files); err != nil {
		return result, err
	}
	manifest := Manifest{
		SchemaVersion:    manifestSchemaVersion,
		Version:          options.Version,
		Platform:         options.Platform,
		CLI:              "bin/" + options.Platform + "/" + platformExecutable(options.Platform, "hcs-tf"),
		TerraformVersion: versions.TerraformVersion,
		Provider:         "registry.terraform.io/huaweicloud/hcs",
		ProviderVersion:  versions.ProviderVersion,
		Files:            map[string]string{},
		Notices: []string{
			projectLicensePath,
			"THIRD_PARTY.md",
			"bundle/licenses/terraform-" + options.Platform + "-LICENSE.txt",
			"bundle/licenses/hcs-LICENSE",
			"bundle/licenses/hcs-sdk-APACHE-LICENSE.txt",
			"bundle/licenses/third-party/THIRD_PARTY_NOTICES.md",
			"bundle/provider-source/terraform-provider-hcs-" + versions.ProviderVersion + ".tar.gz",
		},
	}
	for _, file := range files {
		hash, err := digestFileOrData(file)
		if err != nil {
			return result, fmt.Errorf("%s: %w", file.target, err)
		}
		manifest.Files[file.target] = hash
	}
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return result, err
	}
	files = append(files, archiveFile{target: "release.json", mode: 0644, data: append(manifestData, '\n')})
	slices.SortFunc(files, func(a, b archiveFile) int { return strings.Compare(a.target, b.target) })
	if err := writeArchive(archivePath, files); err != nil {
		return result, err
	}
	if err := writeSidecar(archivePath); err != nil {
		_ = os.Remove(archivePath)
		return result, err
	}
	if tarballPath != "" {
		if err := writeTarball(tarballPath, files); err != nil {
			_ = os.Remove(archivePath + ".sha256")
			_ = os.Remove(archivePath)
			return result, err
		}
		if err := writeSidecar(tarballPath); err != nil {
			_ = os.Remove(tarballPath)
			_ = os.Remove(archivePath + ".sha256")
			_ = os.Remove(archivePath)
			return result, err
		}
	}
	result = Result{Archive: archivePath, Manifest: manifest}
	return result, nil
}

func readVersions(path string) (sourceManifest, error) {
	var versions sourceManifest
	data, err := os.ReadFile(path)
	if err != nil {
		return versions, err
	}
	if err := json.Unmarshal(data, &versions); err != nil {
		return versions, fmt.Errorf("invalid sources manifest: %w", err)
	}
	if versions.TerraformVersion != "1.17.1" || versions.ProviderVersion != "2.4.29" {
		return versions, fmt.Errorf("unsupported release versions: Terraform %q, HCS Provider %q", versions.TerraformVersion, versions.ProviderVersion)
	}
	return versions, nil
}

func collectFiles(workspace, platform string, versions sourceManifest) ([]archiveFile, error) {
	root := filepath.Join(workspace, "m0-poc")
	providerZip := fmt.Sprintf("terraform-provider-hcs_%s_%s.zip", versions.ProviderVersion, platform)
	sourceArchive := fmt.Sprintf("terraform-provider-hcs-%s.tar.gz", versions.ProviderVersion)
	files := []archiveFile{
		{source: filepath.Join(workspace, "skill", "SKILL.md"), target: "SKILL.md", mode: 0644},
		{source: filepath.Join(workspace, projectLicensePath), target: projectLicensePath, mode: 0644},
		{source: filepath.Join(workspace, "THIRD_PARTY.md"), target: "THIRD_PARTY.md", mode: 0644},
		{source: filepath.Join(workspace, "dist", platform, platformExecutable(platform, "hcs-tf")), target: "bin/" + platform + "/" + platformExecutable(platform, "hcs-tf"), mode: 0755},
		{source: filepath.Join(root, "bundle", "bin", platform, platformExecutable(platform, "terraform")), target: "bundle/bin/" + platform + "/" + platformExecutable(platform, "terraform"), mode: 0755},
		{source: filepath.Join(root, "bundle", "provider-mirror", "registry.terraform.io", "huaweicloud", "hcs", providerZip), target: "bundle/provider-mirror/registry.terraform.io/huaweicloud/hcs/" + providerZip, mode: 0644},
		{source: filepath.Join(root, "bundle", "provider-source", sourceArchive), target: "bundle/provider-source/" + sourceArchive, mode: 0644},
		{source: filepath.Join(root, "bundle", "catalog", "providers-schema.json"), target: "bundle/catalog/providers-schema.json", mode: 0644},
		{source: filepath.Join(root, "bundle", "licenses", "terraform-"+platform+"-LICENSE.txt"), target: "bundle/licenses/terraform-" + platform + "-LICENSE.txt", mode: 0644},
		{source: filepath.Join(root, "bundle", "licenses", "hcs-LICENSE"), target: "bundle/licenses/hcs-LICENSE", mode: 0644},
		{source: filepath.Join(root, "bundle", "licenses", "hcs-sdk-APACHE-LICENSE.txt"), target: "bundle/licenses/hcs-sdk-APACHE-LICENSE.txt", mode: 0644},
		{source: filepath.Join(root, "manifests", "sources.json"), target: "manifests/sources.json", mode: 0644},
		{source: filepath.Join(root, "manifests", "provider-lock.hcl"), target: "manifests/provider-lock.hcl", mode: 0644},
		{source: filepath.Join(root, "manifests", "upstream", "terraform_1.17.1_SHA256SUMS"), target: "manifests/upstream/terraform_1.17.1_SHA256SUMS", mode: 0644},
		{source: filepath.Join(root, "manifests", "upstream", "terraform_1.17.1_SHA256SUMS.sig"), target: "manifests/upstream/terraform_1.17.1_SHA256SUMS.sig", mode: 0644},
		{source: filepath.Join(root, "manifests", "upstream", "terraform-provider-hcs_2.4.29_SHA256SUMS"), target: "manifests/upstream/terraform-provider-hcs_2.4.29_SHA256SUMS", mode: 0644},
		{source: filepath.Join(root, "manifests", "upstream", "terraform-provider-hcs_2.4.29_SHA256SUMS.sig"), target: "manifests/upstream/terraform-provider-hcs_2.4.29_SHA256SUMS.sig", mode: 0644},
		{source: filepath.Join(root, "manifests", "upstream", "hashicorp-public-key.asc"), target: "manifests/upstream/hashicorp-public-key.asc", mode: 0644},
		{source: filepath.Join(root, "manifests", "upstream", "huaweicloud-public-key.asc"), target: "manifests/upstream/huaweicloud-public-key.asc", mode: 0644},
		{source: filepath.Join(root, "reports", "license-report.md"), target: "reports/license-report.md", mode: 0644},
		{source: filepath.Join(root, "reports", "compatibility-report.md"), target: "reports/compatibility-report.md", mode: 0644},
		{source: filepath.Join(root, "reports", "upstream-signatures.md"), target: "reports/upstream-signatures.md", mode: 0644},
	}
	for _, spec := range []struct{ sourceDir, targetDir string }{
		{filepath.Join(workspace, "skill", "references"), "references"},
		{filepath.Join(workspace, "examples"), "examples"},
		{filepath.Join(root, "bundle", "licenses", "third-party"), "bundle/licenses/third-party"},
	} {
		collected, err := collectDirectory(spec.sourceDir, spec.targetDir)
		if err != nil {
			return nil, err
		}
		files = append(files, collected...)
	}
	runtimePath := filepath.Join(root, "manifests", "runtime.sha256")
	runtimeData, err := os.ReadFile(runtimePath)
	if err != nil {
		return nil, err
	}
	targetRuntime := "bin/" + platform + "/" + platformExecutable(platform, "terraform")
	providerRuntime := "provider-mirror/registry.terraform.io/huaweicloud/hcs/" + providerZip
	if err := verifyRuntimeHashes(root, runtimeData, targetRuntime, providerRuntime); err != nil {
		return nil, err
	}
	var filtered []string
	for _, line := range strings.Split(string(runtimeData), "\n") {
		parts := strings.Fields(line)
		if len(parts) == 2 && parts[1] == targetRuntime {
			filtered = append(filtered, parts[0]+"  "+parts[1])
		}
	}
	if len(filtered) != 1 {
		return nil, fmt.Errorf("runtime.sha256 must contain exactly one entry for %s", targetRuntime)
	}
	for _, line := range strings.Split(string(runtimeData), "\n") {
		parts := strings.Fields(line)
		if len(parts) == 2 && parts[1] == providerRuntime {
			filtered = append(filtered, parts[0]+"  "+parts[1])
		}
	}
	if len(filtered) != 2 {
		return nil, fmt.Errorf("runtime.sha256 must contain one entry for the target Provider")
	}
	files = append(files, archiveFile{target: "manifests/runtime.sha256", mode: 0644, data: []byte(strings.Join(filtered, "\n") + "\n")})

	var problems []error
	for _, file := range files {
		if file.data != nil {
			continue
		}
		info, err := os.Lstat(file.source)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", file.target, err))
			continue
		}
		if !info.Mode().IsRegular() {
			problems = append(problems, fmt.Errorf("%s must be a regular file", file.target))
		}
	}
	if len(problems) != 0 {
		return nil, errors.Join(problems...)
	}
	cliPath := filepath.Join(workspace, "dist", platform, platformExecutable(platform, "hcs-tf"))
	if err := verifyCLIExecutable(cliPath, platform); err != nil {
		return nil, err
	}
	return files, nil
}

func verifyCLIExecutable(path, platform string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	switch platform {
	case "linux_amd64":
		if len(data) < 20 ||
			!slices.Equal(data[:4], []byte{0x7f, 'E', 'L', 'F'}) ||
			data[4] != 2 ||
			data[5] != 1 ||
			binary.LittleEndian.Uint16(data[18:20]) != 62 {
			return fmt.Errorf("CLI is not a Linux AMD64 executable: %s", path)
		}
	case "windows_amd64":
		if len(data) < 0x46 || !slices.Equal(data[:2], []byte{'M', 'Z'}) {
			return fmt.Errorf("CLI is not a Windows AMD64 executable: %s", path)
		}
		peOffset := int(binary.LittleEndian.Uint32(data[0x3c:0x40]))
		if peOffset < 0 || peOffset+6 > len(data) ||
			!slices.Equal(data[peOffset:peOffset+4], []byte{'P', 'E', 0, 0}) ||
			binary.LittleEndian.Uint16(data[peOffset+4:peOffset+6]) != 0x8664 {
			return fmt.Errorf("CLI is not a Windows AMD64 executable: %s", path)
		}
	default:
		return fmt.Errorf("unsupported platform %q", platform)
	}
	return nil
}

func verifyRuntimeHashes(root string, runtimeData []byte, names ...string) error {
	expected := map[string]string{}
	for _, line := range strings.Split(string(runtimeData), "\n") {
		parts := strings.Fields(line)
		if len(parts) == 2 {
			expected[parts[1]] = parts[0]
		}
	}
	for _, name := range names {
		hash, exists := expected[name]
		if !exists {
			return fmt.Errorf("runtime.sha256 is missing %s", name)
		}
		actual, err := fileHash(filepath.Join(root, "bundle", filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		if actual != hash {
			return fmt.Errorf("SHA256 mismatch: %s", name)
		}
	}
	return nil
}

func collectDirectory(source, target string) ([]archiveFile, error) {
	var files []archiveFile
	err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected regular file: %s", path)
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		files = append(files, archiveFile{
			source: path,
			target: filepath.ToSlash(filepath.Join(target, relative)),
			mode:   0644,
		})
		return nil
	})
	return files, err
}

func digestFileOrData(file archiveFile) (string, error) {
	hash := sha256.New()
	if file.data != nil {
		_, _ = hash.Write(file.data)
		return hex.EncodeToString(hash.Sum(nil)), nil
	}
	input, err := os.Open(file.source)
	if err != nil {
		return "", err
	}
	defer input.Close()
	if _, err := io.Copy(hash, input); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func validateSBOMLicenseReferences(files []archiveFile) error {
	targets := make(map[string]archiveFile, len(files))
	for _, file := range files {
		if _, exists := targets[file.target]; exists {
			return fmt.Errorf("archive contains duplicate target %s", file.target)
		}
		targets[file.target] = file
	}
	sbomFile, exists := targets[sbomArchivePath]
	if !exists {
		return fmt.Errorf("release is missing %s", sbomArchivePath)
	}
	var sbomData []byte
	var err error
	if sbomFile.data != nil {
		sbomData = sbomFile.data
	} else {
		sbomData, err = os.ReadFile(sbomFile.source)
		if err != nil {
			return fmt.Errorf("read %s: %w", sbomArchivePath, err)
		}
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
	if err := json.Unmarshal(sbomData, &document); err != nil {
		return fmt.Errorf("parse %s: %w", sbomArchivePath, err)
	}
	var problems []string
	for _, component := range document.Packages {
		for _, reference := range component.ExternalRefs {
			if reference.Type != "license-file" {
				continue
			}
			locator := reference.Locator
			if locator == "" || strings.Contains(locator, "\\") || path.IsAbs(locator) ||
				path.Clean(locator) != locator || locator == ".." || strings.HasPrefix(locator, "../") {
				problems = append(problems, fmt.Sprintf("%s has unsafe license-file locator %q", component.Name, locator))
				continue
			}
			isProjectLicense := component.Name == "hcs-tf" && locator == projectLicensePath
			if !isProjectLicense && !strings.HasPrefix(locator, licenseEvidenceRoot) {
				problems = append(problems, fmt.Sprintf(
					"%s has license-file locator outside %s: %q",
					component.Name,
					licenseEvidenceRoot,
					locator,
				))
				continue
			}
			if _, ok := targets[locator]; !ok {
				problems = append(problems, fmt.Sprintf("%s has license-file locator outside archive %q", component.Name, locator))
			}
		}
	}
	if len(problems) == 0 {
		return nil
	}
	const displayedProblems = 10
	shown := problems
	remaining := 0
	if len(shown) > displayedProblems {
		remaining = len(shown) - displayedProblems
		shown = shown[:displayedProblems]
	}
	message := strings.Join(shown, "; ")
	if remaining != 0 {
		message += fmt.Sprintf("; and %d more", remaining)
	}
	return fmt.Errorf("SBOM has %d invalid license-file references: %s", len(problems), message)
}

func writeArchive(path string, files []archiveFile) error {
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	writer := zip.NewWriter(temp)
	for _, file := range files {
		header := &zip.FileHeader{Name: file.target, Method: zip.Deflate}
		header.SetMode(file.mode)
		header.SetModTime(fixedArchiveTime)
		entry, err := writer.CreateHeader(header)
		if err != nil {
			writer.Close()
			temp.Close()
			return err
		}
		if file.data != nil {
			_, err = entry.Write(file.data)
		} else {
			var input *os.File
			input, err = os.Open(file.source)
			if err == nil {
				_, err = io.Copy(entry, input)
				input.Close()
			}
		}
		if err != nil {
			writer.Close()
			temp.Close()
			return err
		}
	}
	if err := writer.Close(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

func writeTarball(path string, files []archiveFile) error {
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	compressed, err := gzip.NewWriterLevel(temp, gzip.BestCompression)
	if err != nil {
		temp.Close()
		return err
	}
	compressed.Header.ModTime = fixedArchiveTime
	compressed.Header.OS = 255
	writer := tar.NewWriter(compressed)
	for _, file := range files {
		size := int64(len(file.data))
		if file.data == nil {
			info, err := os.Stat(file.source)
			if err != nil {
				writer.Close()
				compressed.Close()
				temp.Close()
				return err
			}
			size = info.Size()
		}
		header := &tar.Header{
			Name:     file.target,
			Mode:     int64(file.mode.Perm()),
			Size:     size,
			Typeflag: tar.TypeReg,
			ModTime:  fixedArchiveTime,
			Format:   tar.FormatUSTAR,
		}
		if err := writer.WriteHeader(header); err != nil {
			writer.Close()
			compressed.Close()
			temp.Close()
			return err
		}
		if file.data != nil {
			_, err = writer.Write(file.data)
		} else {
			var input *os.File
			input, err = os.Open(file.source)
			if err == nil {
				_, err = io.CopyN(writer, input, size)
				input.Close()
			}
		}
		if err != nil {
			writer.Close()
			compressed.Close()
			temp.Close()
			return err
		}
	}
	if err := writer.Close(); err != nil {
		compressed.Close()
		temp.Close()
		return err
	}
	if err := compressed.Close(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

func writeSidecar(path string) error {
	hash, err := fileHash(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path+".sha256", []byte(fmt.Sprintf("%s  %s\n", hash, filepath.Base(path))), 0600)
}

func fileHash(path string) (string, error) {
	input, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer input.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, input); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func platformExecutable(platform, tool string) string {
	if platform == "windows_amd64" {
		return tool + ".exe"
	}
	return tool
}
