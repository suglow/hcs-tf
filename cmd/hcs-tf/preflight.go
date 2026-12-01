package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"

	"hcs-tf/internal/generate"
)

// Stage the parsed project for offline validation. Only the recognized
// deployment version and Provider declarations are adapted for the mock runner.
func prepareProject(src, dst string) (int, error) {
	total := 0
	pinned := false
	for _, sub := range []string{"", "tests"} {
		dir := filepath.Join(src, sub)
		if sub != "" {
			st, err := os.Lstat(dir)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return 0, err
			}
			if !st.IsDir() {
				return 0, fmt.Errorf("tests must be a directory")
			}
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return 0, err
		}
		for _, e := range entries {
			name := e.Name()
			test := strings.HasSuffix(name, ".tftest.hcl")
			if !test && !(sub == "" && strings.HasSuffix(name, ".tf")) {
				if strings.HasSuffix(name, ".tf.json") || strings.HasSuffix(name, ".tftest.json") || strings.Contains(name, ".tfvars") {
					return 0, fmt.Errorf("unsupported input %s", name)
				}
				continue
			}
			if !e.Type().IsRegular() {
				return 0, fmt.Errorf("expected regular file: %s", name)
			}
			rel := filepath.Join(sub, name)
			data, err := os.ReadFile(filepath.Join(src, rel))
			if err != nil {
				return 0, err
			}
			file, ds := hclsyntax.ParseConfig(data, rel, hcl.InitialPos)
			if ds.HasErrors() {
				return 0, fmt.Errorf("%s", ds.Error())
			}
			body := file.Body.(*hclsyntax.Body)
			if test {
				var count int
				count, err = checkTest(body)
				total += count
			} else {
				var hasPin bool
				var legacy *hclsyntax.Block
				hasPin, legacy, err = checkModule(body)
				pinned = pinned || hasPin
				if legacy != nil && err == nil {
					span := legacy.Range()
					data = slices.Concat(data[:span.Start.Byte], []byte(strings.TrimSuffix(providerConfig, "\n")), data[span.End.Byte:])
				}
			}
			if err != nil {
				return 0, fmt.Errorf("%s: %w", rel, err)
			}
			if err = os.MkdirAll(filepath.Join(dst, sub), 0700); err != nil {
				return 0, err
			}
			if err = os.WriteFile(filepath.Join(dst, rel), data, 0600); err != nil {
				return 0, err
			}
		}
	}
	if !pinned {
		return 0, fmt.Errorf("expected pinned huaweicloud/hcs 2.4.29")
	}
	if total == 0 {
		return 0, fmt.Errorf("expected at least one mock plan")
	}
	return total, nil
}

func checkTest(body *hclsyntax.Body) (int, error) {
	mock, runs := false, 0
	for _, b := range body.Blocks {
		switch b.Type {
		case "mock_provider":
			if len(b.Labels) != 1 || b.Labels[0] != "hcs" || b.Body.Attributes["alias"] != nil || b.Body.Attributes["source"] != nil {
				return 0, fmt.Errorf("expected local default mock_provider hcs")
			}
			mock = true
		case "run":
			command := b.Body.Attributes["command"]
			if command == nil || hcl.ExprAsKeyword(command.Expr) != "plan" || b.Body.Attributes["providers"] != nil {
				return 0, fmt.Errorf("each run must explicitly plan with the default mock")
			}
			for _, nested := range b.Body.Blocks {
				if nested.Type != "assert" && nested.Type != "variables" &&
					nested.Type != "override_resource" && nested.Type != "override_data" {
					return 0, fmt.Errorf("unsupported run block %s", nested.Type)
				}
				if nested.Type == "override_resource" || nested.Type == "override_data" {
					during := nested.Body.Attributes["override_during"]
					if during == nil || hcl.ExprAsKeyword(during.Expr) != "plan" ||
						nested.Body.Attributes["target"] == nil || nested.Body.Attributes["values"] == nil {
						return 0, fmt.Errorf("%s must target a value and override during plan", nested.Type)
					}
				}
			}
			runs++
		case "variables", "override_resource", "override_data":
		default:
			return 0, fmt.Errorf("unsupported test block %s", b.Type)
		}
	}
	if !mock || runs == 0 {
		return 0, fmt.Errorf("each test file needs a default HCS mock and a plan run")
	}
	return runs, nil
}

func checkModule(body *hclsyntax.Body) (bool, *hclsyntax.Block, error) {
	pinned := false
	var legacy *hclsyntax.Block
	for _, b := range body.Blocks {
		switch b.Type {
		case "terraform":
			for _, child := range b.Body.Blocks {
				if child.Type != "required_providers" {
					return false, nil, fmt.Errorf("unsupported terraform block %s", child.Type)
				}
				attrs := child.Body.Attributes
				if len(attrs) != 1 || attrs["hcs"] == nil {
					return false, nil, fmt.Errorf("expected only the HCS provider")
				}
				v, d := attrs["hcs"].Expr.Value(nil)
				if d.HasErrors() {
					return false, nil, fmt.Errorf("invalid provider pin")
				}
				if v.RawEquals(cty.StringVal("= 2.4.29")) {
					version := b.Body.Attributes["required_version"]
					if pinned || len(b.Labels) != 0 || len(child.Labels) != 0 ||
						len(b.Body.Blocks) != 1 || len(child.Body.Blocks) != 0 ||
						len(b.Body.Attributes) != 1 || version == nil {
						return false, nil, fmt.Errorf("expected only the Terraform 0.12 deployment declarations")
					}
					constraint, diagnostics := version.Expr.Value(nil)
					if diagnostics.HasErrors() || !constraint.RawEquals(cty.StringVal(generate.DeploymentTerraformConstraint)) {
						return false, nil, fmt.Errorf("expected Terraform deployment constraint %q", generate.DeploymentTerraformConstraint)
					}
					pinned, legacy = true, b
					continue
				}
				if !v.Type().IsObjectType() {
					return false, nil, fmt.Errorf("invalid provider pin")
				}
				fields := v.AsValueMap()
				if len(fields) != 2 || !fields["source"].RawEquals(cty.StringVal("huaweicloud/hcs")) || !(fields["version"].RawEquals(cty.StringVal("= 2.4.29")) || fields["version"].RawEquals(cty.StringVal("2.4.29"))) {
					return false, nil, fmt.Errorf("expected pinned huaweicloud/hcs 2.4.29")
				}
				if legacy != nil {
					return false, nil, fmt.Errorf("multiple HCS provider declarations")
				}
				pinned = true
			}
		case "resource", "data":
			if len(b.Labels) != 2 || !strings.HasPrefix(b.Labels[0], "hcs_") || b.Body.Attributes["provider"] != nil {
				return false, nil, fmt.Errorf("expected default HCS resource binding")
			}
		case "variable", "locals", "output":
		default:
			return false, nil, fmt.Errorf("unsupported module block %s", b.Type)
		}
	}
	return pinned, legacy, nil
}
