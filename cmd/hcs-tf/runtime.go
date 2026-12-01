package main

import (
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

type toolchain struct{ binary, mirror, config string }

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
	zip := "provider-mirror/" + address + "/terraform-provider-hcs_2.4.29_" + platform + ".zip"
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
	for _, name := range []string{bin, zip} {
		if err := verify(filepath.Join(root, "bundle", filepath.FromSlash(name)), sums[name]); err != nil {
			return rt, err
		}
	}
	rt.binary = filepath.Join(root, "bundle", filepath.FromSlash(bin))
	rt.mirror = filepath.Join(root, "bundle", "provider-mirror")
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
	rt.config = filepath.Join(dir, "terraform.rc")
	path := strings.NewReplacer("${", "$${", "%{", "%%{").Replace(filepath.ToSlash(rt.mirror))
	data := fmt.Sprintf("disable_checkpoint = true\nprovider_installation {\n filesystem_mirror {\n path = %s\n include = [%q]\n }\n}\n", strconv.Quote(path), address)
	return os.WriteFile(rt.config, []byte(data), 0600)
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
