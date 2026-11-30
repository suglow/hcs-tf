package main

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func platformBinary(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func packagedExecutable(root string) string {
	return filepath.Join(root, "bin", runtime.GOOS+"_"+runtime.GOARCH, platformBinary("hcs-tf"))
}

func linkOrCopy(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	if err := os.Link(source, destination); err == nil {
		return nil
	}
	if err := os.Symlink(source, destination); err == nil {
		return nil
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.Create(destination)
	if err != nil {
		return err
	}
	if _, err = io.Copy(output, input); err != nil {
		_ = output.Close()
		return err
	}
	if err = output.Close(); err != nil {
		return err
	}
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	return os.Chmod(destination, info.Mode().Perm())
}

func makeReadOnlyExecutablePackage(t *testing.T, sourceRoot string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "HCS 发布包 空格")
	providerZip := "terraform-provider-hcs_2.4.29_" + runtime.GOOS + "_" + runtime.GOARCH + ".zip"
	for _, relative := range []string{
		"manifests/sources.json",
		"manifests/runtime.sha256",
		"manifests/provider-lock.hcl",
		"bundle/catalog/providers-schema.json",
		"bundle/bin/" + runtime.GOOS + "_" + runtime.GOARCH + "/" + platformBinary("terraform"),
		"bundle/provider-mirror/registry.terraform.io/huaweicloud/hcs/" + providerZip,
	} {
		if err := linkOrCopy(
			filepath.Join(sourceRoot, filepath.FromSlash(relative)),
			filepath.Join(root, filepath.FromSlash(relative)),
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(packagedExecutable(root)), 0755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return root
	}
	var directories []string
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			directories = append(directories, path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, directory := range directories {
			_ = os.Chmod(directory, 0755)
		}
	})
	for index := len(directories) - 1; index >= 0; index-- {
		if err := os.Chmod(directories[index], 0555); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func packageSnapshot(t *testing.T, root string) string {
	t.Helper()
	var entries []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		kind, size, modified := "file", strconv.FormatInt(info.Size(), 10), info.ModTime().UTC().Format("2006-01-02T15:04:05.000000000Z")
		if entry.IsDir() {
			kind, size, modified = "directory", "-", "-"
		}
		entries = append(entries, strings.Join([]string{
			filepath.ToSlash(relative),
			kind,
			info.Mode().String(),
			size,
			modified,
		}, "|"))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(entries)
	return strings.Join(entries, "\n")
}

func TestPackagedCommandsResolveBundleRootFromUnrelatedDirectory(t *testing.T) {
	sourceRoot := os.Getenv("HCS_TF_TEST_PACKAGE")
	if sourceRoot == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to run the packaged Terraform commands")
	}
	root := makeReadOnlyExecutablePackage(t, sourceRoot)
	executable := packagedExecutable(root)
	before := packageSnapshot(t, root)
	working := t.TempDir()
	oldWorking, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(working); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWorking)
	})

	runJSON := func(args ...string) (int, []byte) {
		t.Helper()
		var out bytes.Buffer
		code := runWithExecutable(args, &out, executable)
		if !json.Valid(out.Bytes()) {
			t.Fatalf("%v produced invalid JSON: %s", args, out.String())
		}
		return code, out.Bytes()
	}

	if code, out := runJSON("catalog", "list", "--json"); code != 0 {
		t.Fatalf("catalog exit %d: %s", code, out)
	}
	spec := writeGenerateSpec(t, vpcSubnetSpec)
	project := filepath.Join(working, "生成 工程")
	if code, out := runJSON("generate", "--spec", spec, "--out", project, "--json"); code != 0 {
		t.Fatalf("generate exit %d: %s", code, out)
	}
	if code, out := runJSON("validate", "--project", project, "--out", filepath.Join(working, "运行 报告"), "--json"); code != 0 {
		t.Fatalf("validate exit %d: %s", code, out)
	}
	if code, out := runJSON("doctor", "--json"); code != 0 {
		t.Fatalf("doctor exit %d: %s", code, out)
	}
	after := packageSnapshot(t, root)
	if after != before {
		beforeLines := strings.Split(before, "\n")
		afterLines := strings.Split(after, "\n")
		for index := 0; index < len(beforeLines) || index < len(afterLines); index++ {
			var beforeLine, afterLine string
			if index < len(beforeLines) {
				beforeLine = beforeLines[index]
			}
			if index < len(afterLines) {
				afterLine = afterLines[index]
			}
			if beforeLine != afterLine {
				t.Fatalf("default commands modified the package:\nbefore: %s\nafter:  %s", beforeLine, afterLine)
			}
		}
		t.Fatal("default commands modified the package")
	}
}

func TestExplicitBundleAlwaysWinsOverExecutableLayout(t *testing.T) {
	sourceRoot := os.Getenv("HCS_TF_TEST_PACKAGE")
	if sourceRoot == "" {
		t.Skip("set HCS_TF_TEST_PACKAGE to use the real catalog")
	}
	validRoot := makeReadOnlyExecutablePackage(t, sourceRoot)
	executable := packagedExecutable(validRoot)

	var explicitOut bytes.Buffer
	code := runWithExecutable([]string{"catalog", "list", "--bundle", sourceRoot, "--json"}, &explicitOut, executable)
	if code != 0 {
		t.Fatalf("explicit development root failed: %s", explicitOut.String())
	}

	wrong := filepath.Join(t.TempDir(), "不存在的超级目录")
	var wrongOut bytes.Buffer
	code = runWithExecutable([]string{"catalog", "list", "--bundle", wrong, "--json"}, &wrongOut, executable)
	var result report
	if err := json.Unmarshal(wrongOut.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if code != 2 || !strings.Contains(result.Detail, wrong) {
		t.Fatalf("explicit wrong root was not honored: %d %s", code, wrongOut.String())
	}
}

func TestDefaultBundleRootReportsMissingManifest(t *testing.T) {
	root := filepath.Join(t.TempDir(), "缺少 清单")
	executable := packagedExecutable(root)
	var out bytes.Buffer
	code := runWithExecutable([]string{"catalog", "list", "--json"}, &out, executable)
	var result report
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if code != 2 || !strings.Contains(result.Detail, "cannot locate package root") {
		t.Fatalf("exit %d: %s", code, out.String())
	}
}

func TestDefaultBundleRootSupportsDevelopmentLayout(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "manifests"), 0755); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(root, platformBinary("hcs-tf"))
	got, err := resolveBundleRoot(executable, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("bundle root %q, want %q", got, root)
	}
}

func TestSkillUsesDefaultPackageRootResolution(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "skill", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, command := range []string{
		"doctor --json",
		"catalog show <type> --json",
		"hcs-tf generate --spec <spec.json> --out <project-r1> --json",
		"hcs-tf validate --project <project-r1> --out <runs> --json",
	} {
		if !strings.Contains(text, command) {
			t.Fatalf("Skill does not show default package-root command %q", command)
		}
	}
}
