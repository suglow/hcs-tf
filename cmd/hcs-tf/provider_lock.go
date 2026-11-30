package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var errPackageProviderLock = errors.New("package provider lock")

func readProviderLock(root string) ([]byte, error) {
	path := filepath.Join(root, "manifests", "provider-lock.hcl")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errPackageProviderLock, err)
	}
	text := string(data)
	for _, required := range []string{
		`provider "registry.terraform.io/huaweicloud/hcs"`,
		`version     = "2.4.29"`,
		`constraints = "2.4.29"`,
		`"h1:KBt9YkGTrDr6Xt4EV2vD1TK0KrG3O979BbIOcOSU5ys="`,
		`"h1:yaFAI8Dd1RpRRJtqr8WkFFXy9EWH6fuZ+fvrKi6joRE="`,
	} {
		if !strings.Contains(text, required) {
			return nil, fmt.Errorf("%w: provider lock is missing %q", errPackageProviderLock, required)
		}
	}
	return data, nil
}

func stageProviderLock(root, project, destination string) error {
	source := filepath.Join(project, ".terraform.lock.hcl")
	info, err := os.Lstat(source)
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return fmt.Errorf("provider lock must be a regular file")
		}
	case os.IsNotExist(err):
		data, readErr := readProviderLock(root)
		if readErr != nil {
			return readErr
		}
		return os.WriteFile(filepath.Join(destination, ".terraform.lock.hcl"), data, 0600)
	default:
		return err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(destination, ".terraform.lock.hcl"), data, 0600)
}
