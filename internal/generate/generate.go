package generate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclwrite"

	"hcs-tf/internal/catalog"
)

const providerModule = `terraform {
  required_version = "= 1.17.1"

  required_providers {
    hcs = {
      source  = "huaweicloud/hcs"
      version = "= 2.4.29"
    }
  }
}

`

type Report struct {
	SchemaVersion  int      `json:"schema_version"`
	Name           string   `json:"name"`
	Provider       string   `json:"provider"`
	ProviderVer    string   `json:"provider_version"`
	ResourceCount  int      `json:"resource_count"`
	ReferenceCount int      `json:"reference_count"`
	Resources      []string `json:"resources"`
}

func Generate(c catalog.Catalog, spec Spec, output string) (Report, error) {
	var report Report
	resolved, err := resolve(spec, c)
	if err != nil {
		return report, err
	}
	parent := filepath.Dir(output)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return report, err
	}
	if _, err := os.Lstat(output); err == nil {
		return report, fmt.Errorf("output path already exists: %s", output)
	} else if !os.IsNotExist(err) {
		return report, err
	}
	work, err := os.MkdirTemp(parent, "."+filepath.Base(output)+".tmp-")
	if err != nil {
		return report, err
	}
	defer os.RemoveAll(work)

	main, err := renderMain(resolved)
	if err != nil {
		return report, err
	}
	test := []byte(renderTest(resolved))
	report = Report{
		SchemaVersion: SchemaVersion,
		Name:          resolved.Name,
		Provider:      catalog.Address,
		ProviderVer:   catalog.Version,
		ResourceCount: len(resolved.Resources),
		Resources:     make([]string, 0, len(resolved.Resources)),
	}
	for _, resource := range resolved.Resources {
		report.Resources = append(report.Resources, resource.LogicalID)
		report.ReferenceCount += len(resolved.references[resource.LogicalID])
	}
	reportData, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return Report{}, err
	}
	files := map[string][]byte{
		"main.tf":                main,
		"mock.tftest.hcl":        test,
		"generation-report.json": append(reportData, '\n'),
		"README.md":              renderReadme(resolved),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(work, name), data, 0600); err != nil {
			return Report{}, err
		}
	}
	if err := os.Rename(work, output); err != nil {
		return Report{}, err
	}
	return report, nil
}

func renderMain(spec resolvedSpec) ([]byte, error) {
	file := hclwrite.NewEmptyFile()
	provider, diagnostics := hclwrite.ParseConfig([]byte(providerModule), "provider.tf", hcl.InitialPos)
	if diagnostics.HasErrors() {
		return nil, fmt.Errorf("render provider block: %s", diagnostics.Error())
	}
	file.Body().AppendUnstructuredTokens(provider.Body().BuildTokens(nil))
	for _, resource := range spec.Resources {
		block := file.Body().AppendNewBlock("resource", []string{resource.Type, resource.LogicalID})
		for _, name := range sortedArgumentNames(resource.Arguments) {
			value := resource.Arguments[name]
			if ref, ok := asReference(value); ok {
				block.Body().SetAttributeTraversal(name, hcl.Traversal{
					hcl.TraverseRoot{Name: spec.resourcesByID()[ref.resource].Type},
					hcl.TraverseAttr{Name: ref.resource},
					hcl.TraverseAttr{Name: ref.attribute},
				})
				continue
			}
			converted, err := attributeValue(value)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", resource.LogicalID, name, err)
			}
			block.Body().SetAttributeValue(name, converted)
		}
		file.Body().AppendNewline()
	}
	return hclwrite.Format(file.Bytes()), nil
}

func (spec resolvedSpec) resourcesByID() map[string]Resource {
	resources := make(map[string]Resource, len(spec.Resources))
	for _, resource := range spec.Resources {
		resources[resource.LogicalID] = resource
	}
	return resources
}

func sortedArgumentNames(values map[string]any) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func renderTest(spec resolvedSpec) string {
	var out strings.Builder
	out.WriteString("mock_provider \"hcs\" {\n  override_during = plan\n}\n\n")
	out.WriteString("run \"mock_plan\" {\n  command = plan\n")
	for _, resource := range spec.Resources {
		fmt.Fprintf(&out, "\n  override_resource {\n    target          = %s.%s\n    override_during = plan\n    values = {\n      id = %q\n    }\n  }\n",
			resource.Type, resource.LogicalID, mockID(resource.LogicalID))
	}
	for _, resource := range spec.Resources {
		for _, name := range sortedReferenceNames(spec.references[resource.LogicalID]) {
			ref := spec.references[resource.LogicalID][name]
			fmt.Fprintf(&out, "\n  assert {\n    condition     = %s.%s.%s == %q\n    error_message = %q\n  }\n",
				resource.Type, resource.LogicalID, name, mockID(ref.resource),
				fmt.Sprintf("%s.%s must reference %s.%s.", resource.LogicalID, name, ref.resource, ref.attribute))
		}
	}
	out.WriteString("}\n")
	return out.String()
}

func sortedReferenceNames(values map[string]reference) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func mockID(logicalID string) string {
	return "mock-" + logicalID + "-id"
}

func renderReadme(spec resolvedSpec) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "# %s\n\n", spec.Name)
	out.WriteString("Generated by `hcs-tf` for Terraform 1.17.1 and HCS Provider 2.4.29. The generated test uses only the local HCS mock provider and `command = plan`.\n\n")
	out.WriteString("## Resources\n\n")
	for _, resource := range spec.Resources {
		fmt.Fprintf(&out, "- `%s` (`%s`)\n", resource.LogicalID, resource.Type)
	}
	out.WriteString("\n## Verification\n\n```sh\nhcs-tf validate --project . --out ./runs --json\n```\n\n")
	out.WriteString("Mock plan success does not prove tenant permissions, quotas, available zones, image availability, or deployability. Review service limits and replace planned business inputs before a separately authorized real deployment.\n")
	return []byte(out.String())
}
