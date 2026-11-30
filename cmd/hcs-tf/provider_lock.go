package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

var errPackageProviderLock = errors.New("package provider lock")

func readProviderLock(root string) ([]byte, error) {
	path := filepath.Join(root, "manifests", "provider-lock.hcl")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errPackageProviderLock, err)
	}
	if err := validateProviderLock(data); err != nil {
		return nil, fmt.Errorf("%w: %v", errPackageProviderLock, err)
	}
	return data, nil
}

func validateProviderLock(data []byte) error {
	file, diagnostics := hclsyntax.ParseConfig(data, "provider-lock.hcl", hcl.InitialPos)
	if diagnostics.HasErrors() {
		return fmt.Errorf("invalid HCL: %s", diagnostics.Error())
	}
	body, ok := file.Body.(*hclsyntax.Body)
	if !ok {
		return errors.New("unexpected provider lock body")
	}
	if len(body.Attributes) != 0 {
		return fmt.Errorf("unexpected top-level attribute %q", firstAttributeName(body.Attributes))
	}
	if len(body.Blocks) != 1 {
		return fmt.Errorf("expected exactly one provider block, found %d", len(body.Blocks))
	}
	block := body.Blocks[0]
	if block.Type != "provider" || len(block.Labels) != 1 || block.Labels[0] != "huaweicloud/hcs" && block.Labels[0] != "registry.terraform.io/huaweicloud/hcs" {
		return errors.New(`expected provider "registry.terraform.io/huaweicloud/hcs"`)
	}
	if block.Labels[0] != "registry.terraform.io/huaweicloud/hcs" {
		return errors.New("HCS provider lock must use its canonical registry address")
	}
	if len(block.Body.Blocks) != 0 {
		return fmt.Errorf("unexpected nested block %q", block.Body.Blocks[0].Type)
	}
	for name := range block.Body.Attributes {
		if name != "version" && name != "constraints" && name != "hashes" {
			return fmt.Errorf("unexpected provider attribute %q", name)
		}
	}
	for _, name := range []string{"version", "constraints", "hashes"} {
		if block.Body.Attributes[name] == nil {
			return fmt.Errorf("provider lock is missing %q", name)
		}
	}
	if err := providerLockStringEquals(block.Body.Attributes["version"], "2.4.29"); err != nil {
		return fmt.Errorf("version: %w", err)
	}
	if err := providerLockStringEquals(block.Body.Attributes["constraints"], "2.4.29"); err != nil {
		return fmt.Errorf("constraints: %w", err)
	}
	hashes := block.Body.Attributes["hashes"].Expr
	value, valueDiagnostics := hashes.Value(nil)
	if valueDiagnostics.HasErrors() {
		return fmt.Errorf("hashes: %s", valueDiagnostics.Error())
	}
	if !providerLockHashesEqual(value, []string{
		"h1:KBt9YkGTrDr6Xt4EV2vD1TK0KrG3O979BbIOcOSU5ys=",
		"h1:yaFAI8Dd1RpRRJtqr8WkFFXy9EWH6fuZ+fvrKi6joRE=",
	}) {
		return errors.New("hashes must contain exactly the HCS 2.4.29 Windows and Linux checksums")
	}
	return nil
}

func firstAttributeName(attributes hclsyntax.Attributes) string {
	for name := range attributes {
		return name
	}
	return ""
}

func providerLockStringEquals(attribute *hclsyntax.Attribute, expected string) error {
	value, diagnostics := attribute.Expr.Value(nil)
	if diagnostics.HasErrors() {
		return diagnostics
	}
	if !value.IsKnown() || value.IsNull() || !value.Type().Equals(cty.String) || !value.RawEquals(cty.StringVal(expected)) {
		return fmt.Errorf("expected %q", expected)
	}
	return nil
}

func providerLockHashesEqual(value cty.Value, expected []string) bool {
	if !value.IsKnown() || value.IsNull() ||
		!(value.Type().IsTupleType() || value.Type().IsListType() || value.Type().IsSetType()) {
		return false
	}
	if value.LengthInt() != len(expected) {
		return false
	}
	remaining := make(map[string]bool, len(expected))
	for _, hash := range expected {
		remaining[hash] = true
	}
	iterator := value.ElementIterator()
	for iterator.Next() {
		_, item := iterator.Element()
		if !item.IsKnown() || item.IsNull() || !item.Type().Equals(cty.String) || !remaining[item.AsString()] {
			return false
		}
		delete(remaining, item.AsString())
	}
	return len(remaining) == 0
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
