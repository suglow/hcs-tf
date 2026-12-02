package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const address = "registry.terraform.io/huaweicloud/hcs"
const providerConfig = `terraform {
  required_version = "= 1.17.1"
  required_providers {
    hcs = {
      source  = "huaweicloud/hcs"
      version = "= 2.4.29"
    }
  }
}
`

type toolchain struct {
	binary, mirror, config      string
	binaryArchive, binarySHA256 string
}

func loadRuntime(root string) (toolchain, error) {
	var rt toolchain
	root, err := filepath.Abs(root)
	if err != nil {
		return rt, err
	}
	platform := runtime.GOOS + "_" + runtime.GOARCH
	if platform != "windows_amd64" && platform != "linux_amd64" {
		return rt, fmt.Errorf("unsupported platform %s", platform)
	}
	bin := "bin/" + platform + "/terraform"
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	provider := "provider-mirror/" + address + "/terraform-provider-hcs_2.4.29_" + platform + ".zip"
	raw, err := os.ReadFile(filepath.Join(root, "manifests", "runtime.sha256"))
	if err != nil {
		return rt, err
	}
	sums := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		parts := strings.Fields(line)
		if len(parts) == 2 {
			sums[parts[1]] = parts[0]
		}
	}
	bundle := filepath.Join(root, "bundle")
	rt.binary = filepath.Join(bundle, filepath.FromSlash(bin))
	rt.mirror = filepath.Join(bundle, "provider-mirror")
	if _, err := os.Stat(rt.binary + ".zip"); err == nil {
		rt.binaryArchive, rt.binarySHA256 = rt.binary+".zip", sums[bin]
	} else if !os.IsNotExist(err) {
		return rt, err
	} else if err := verify(rt.binary, sums[bin]); err != nil {
		return rt, err
	}
	if err := verify(filepath.Join(bundle, filepath.FromSlash(provider)), sums[provider]); err != nil {
		return rt, err
	}
	return rt, nil
}
func verify(path, expected string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	hash := sha256.New()
	if _, err = io.Copy(hash, f); err != nil {
		return err
	}
	if fmt.Sprintf("%x", hash.Sum(nil)) != expected {
		return fmt.Errorf("SHA256 mismatch: %s", path)
	}
	return nil
}
func (rt *toolchain) configure(dir string) error {
	if rt.binaryArchive != "" {
		binary := filepath.Join(dir, filepath.Base(rt.binary))
		if err := unpackTerraform(rt.binaryArchive, binary, rt.binarySHA256); err != nil {
			return fmt.Errorf("prepare bundled Terraform: %w", err)
		}
		rt.binary = binary
	}
	rt.config = filepath.Join(dir, "terraform.rc")
	path := strings.NewReplacer("${", "$${", "%{", "%%{").Replace(filepath.ToSlash(rt.mirror))
	data := fmt.Sprintf("disable_checkpoint = true\nprovider_installation {\n filesystem_mirror {\n path = %s\n include = [%q]\n }\n}\n", strconv.Quote(path), address)
	return os.WriteFile(rt.config, []byte(data), 0600)
}

func unpackTerraform(archive, binary, expected string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	entry, err := reader.Open(filepath.Base(binary))
	if err != nil {
		return err
	}
	defer entry.Close()
	out, err := os.OpenFile(binary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hash), entry)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if fmt.Sprintf("%x", hash.Sum(nil)) != expected {
		return fmt.Errorf("SHA256 mismatch: %s", archive)
	}
	return nil
}
func (rt toolchain) exec(ctx context.Context, dir string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, rt.binary, args...)
	cmd.Dir = dir
	cmd.Env = []string{"TF_CLI_CONFIG_FILE=" + rt.config, "TF_IN_AUTOMATION=1", "CHECKPOINT_DISABLE=1"}
	for _, key := range []string{"SystemRoot", "WINDIR", "TEMP", "TMP", "TMPDIR", "PATH"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return data, stderr.Bytes(), fmt.Errorf("terraform %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return data, stderr.Bytes(), nil
}
