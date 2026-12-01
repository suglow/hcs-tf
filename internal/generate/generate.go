package generate

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"

	"hcs-tf/internal/catalog"
)

const DeploymentTerraformConstraint = "~> 0.12.31"

const providerModule = `terraform {
  required_version = "` + DeploymentTerraformConstraint + `"

  required_providers {
    hcs = "= 2.4.29"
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
	Variables      []string `json:"variables,omitempty"`
}

func Generate(c catalog.Catalog, spec Spec, output string, providerLock []byte) (Report, error) {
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
		return report, &os.PathError{Op: "create project", Path: output, Err: os.ErrExist}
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
	test, err := renderTestFile(resolved)
	if err != nil {
		return Report{}, err
	}
	report = Report{
		SchemaVersion:  SchemaVersion,
		Name:           resolved.Name,
		Provider:       catalog.Address,
		ProviderVer:    catalog.Version,
		ResourceCount:  len(resolved.Resources),
		ReferenceCount: countResourceReferences(resolved.assertions),
		Resources:      make([]string, 0, len(resolved.Resources)),
		Variables:      slices.Sorted(maps.Keys(resolved.Variables)),
	}
	for _, resource := range resolved.Resources {
		report.Resources = append(report.Resources, resource.LogicalID)
	}
	reportData, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return Report{}, err
	}
	files := map[string][]byte{
		".terraform.lock.hcl":    providerLock,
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

// AcceptanceTest renders the same test that Generate would write for a spec.
func AcceptanceTest(c catalog.Catalog, spec Spec) ([]byte, error) {
	resolved, err := resolve(spec, c)
	if err != nil {
		return nil, err
	}
	return renderTestFile(resolved)
}

func renderTestFile(spec resolvedSpec) ([]byte, error) {
	rendered, err := renderTest(spec)
	if err != nil {
		return nil, err
	}
	return hclwrite.Format([]byte(rendered)), nil
}

func renderMain(spec resolvedSpec) ([]byte, error) {
	file := hclwrite.NewEmptyFile()
	provider, diagnostics := hclwrite.ParseConfig([]byte(providerModule), "provider.tf", hcl.InitialPos)
	if diagnostics.HasErrors() {
		return nil, fmt.Errorf("render provider block: %s", diagnostics.Error())
	}
	file.Body().AppendUnstructuredTokens(provider.Body().BuildTokens(nil))
	for _, name := range slices.Sorted(maps.Keys(spec.Variables)) {
		variable := spec.Variables[name]
		block := file.Body().AppendNewBlock("variable", []string{name})
		block.Body().SetAttributeRaw("type", rawExpressionTokens(variable.Type))
		if variable.Description != "" {
			block.Body().SetAttributeValue("description", cty.StringVal(variable.Description))
		}
		file.Body().AppendNewline()
	}
	resources := make(map[string]Resource, len(spec.Resources))
	for _, resource := range spec.Resources {
		resources[resource.LogicalID] = resource
	}
	for _, resource := range spec.Resources {
		block := file.Body().AppendNewBlock("resource", []string{resource.Type, resource.LogicalID})
		schema := spec.schemas[resource.LogicalID]
		if err := appendAttributes(block.Body(), resource.Arguments, schema.Block.Attributes, resources, spec.Variables); err != nil {
			return nil, fmt.Errorf("%s: %w", resource.LogicalID, err)
		}
		for _, name := range slices.Sorted(maps.Keys(resource.Blocks)) {
			blockSchema := schema.Block.BlockTypes[name]
			for _, entry := range resource.Blocks[name] {
				child := block.Body().AppendNewBlock(name, nil)
				if err := appendAttributes(child.Body(), entry, blockSchema.Block.Attributes, resources, spec.Variables); err != nil {
					return nil, fmt.Errorf("%s.%s: %w", resource.LogicalID, name, err)
				}
				if len(blockSchema.Block.BlockTypes) != 0 {
					return nil, fmt.Errorf("%s.%s: nested block generation is not supported in schema_version 1", resource.LogicalID, name)
				}
			}
		}
		file.Body().AppendNewline()
	}
	return hclwrite.Format(file.Bytes()), nil
}

func appendAttributes(
	body *hclwrite.Body,
	values map[string]any,
	attributes map[string]attributeSchema,
	resources map[string]Resource,
	variables map[string]Variable,
) error {
	for _, name := range slices.Sorted(maps.Keys(values)) {
		tokens, err := expressionTokens(
			values[name],
			resources,
			variables,
			attributes[name].stringCollectionKind(),
		)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		body.SetAttributeRaw(name, tokens)
	}
	return nil
}

func expressionTokens(
	value any,
	resources map[string]Resource,
	variables map[string]Variable,
	collectionKind valueCollectionKind,
) (hclwrite.Tokens, error) {
	if ref, ok, err := parseReference(value); err != nil {
		return nil, err
	} else if ok {
		target, exists := resources[ref.resource]
		if !exists {
			return nil, fmt.Errorf("reference to unknown resource %q", ref.resource)
		}
		return hclwrite.TokensForTraversal(hcl.Traversal{
			hcl.TraverseRoot{Name: target.Type},
			hcl.TraverseAttr{Name: ref.resource},
			hcl.TraverseAttr{Name: ref.attribute},
		}), nil
	}
	if name, ok, err := parseVariable(value); err != nil {
		return nil, err
	} else if ok {
		return hclwrite.TokensForTraversal(hcl.Traversal{
			hcl.TraverseRoot{Name: "var"},
			hcl.TraverseAttr{Name: name},
		}), nil
	}
	switch typed := value.(type) {
	case nil:
		return hclwrite.TokensForValue(cty.NullVal(cty.DynamicPseudoType)), nil
	case string:
		return hclwrite.TokensForValue(cty.StringVal(typed)), nil
	case bool:
		return hclwrite.TokensForValue(cty.BoolVal(typed)), nil
	case json.Number:
		number, err := cty.ParseNumberVal(typed.String())
		if err != nil {
			return nil, err
		}
		return hclwrite.TokensForValue(number), nil
	case []any:
		if collectionKind != collectionNone && len(typed) == 1 {
			if name, ok, err := parseVariable(typed[0]); err != nil {
				return nil, fmt.Errorf("item 0: %w", err)
			} else if ok {
				if variableCollectionKind(variables[name]) == collectionKind {
					return hclwrite.TokensForTraversal(hcl.Traversal{
						hcl.TraverseRoot{Name: "var"},
						hcl.TraverseAttr{Name: name},
					}), nil
				}
			}
		}
		items := make([]hclwrite.Tokens, len(typed))
		for i, item := range typed {
			tokens, err := expressionTokens(item, resources, variables, collectionNone)
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			items[i] = tokens
		}
		return hclwrite.TokensForTuple(items), nil
	case map[string]any:
		items := make([]hclwrite.ObjectAttrTokens, 0, len(typed))
		for _, name := range slices.Sorted(maps.Keys(typed)) {
			tokens, err := expressionTokens(typed[name], resources, variables, collectionNone)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			keyTokens := hclwrite.TokensForValue(cty.StringVal(name))
			if logicalIDPattern.MatchString(name) {
				keyTokens = hclwrite.TokensForIdentifier(name)
			}
			items = append(items, hclwrite.ObjectAttrTokens{Name: keyTokens, Value: tokens})
		}
		return hclwrite.TokensForObject(items), nil
	default:
		return nil, fmt.Errorf("unsupported JSON value %T", value)
	}
}

func rawExpressionTokens(expression string) hclwrite.Tokens {
	return hclwrite.Tokens{{Type: hclsyntax.TokenIdent, Bytes: []byte(expression)}}
}

func renderTest(spec resolvedSpec) (string, error) {
	var out strings.Builder
	out.WriteString("mock_provider \"hcs\" {\n  override_during = plan\n}\n\n")
	out.WriteString("run \"mock_plan\" {\n  command = plan\n")
	if len(spec.Variables) != 0 {
		out.WriteString("\n  variables {\n")
		for _, name := range slices.Sorted(maps.Keys(spec.Variables)) {
			fmt.Fprintf(&out, "    %s = %s\n", name, mockVariableValue(spec.Variables[name].Type, name))
		}
		out.WriteString("  }\n")
	}
	for _, resource := range spec.Resources {
		fmt.Fprintf(&out, "\n  override_resource {\n    target          = %s.%s\n    override_during = plan\n    values = {\n      id = %q\n    }\n  }\n",
			resource.Type, resource.LogicalID, mockID(resource.LogicalID))
	}
	for index := 0; index < len(spec.assertions); {
		assertion := spec.assertions[index]
		expression := renderPath(assertion.path)
		if assertion.collectionKind != collectionNone {
			var expected []string
			seen := map[string]bool{}
			wholeCollection := false
			wholeVariable := ""
			for index < len(spec.assertions) &&
				spec.assertions[index].collectionKind == assertion.collectionKind &&
				renderPath(spec.assertions[index].path) == expression {
				current := spec.assertions[index]
				if current.wholeCollection {
					wholeCollection = true
					wholeVariable = current.variable
				} else if current.kind != assertionCountOnly {
					value, err := renderAssertionValue(current)
					if err != nil {
						return "", err
					}
					if assertion.collectionKind != collectionSet || !seen[value] {
						expected = append(expected, value)
						if assertion.collectionKind == collectionSet {
							seen[value] = true
						}
					}
				}
				index++
			}
			expectedExpression := renderCollectionLiteral(assertion.collectionKind, expected)
			if wholeCollection {
				expectedExpression = "var." + wholeVariable
			}
			condition := expression + " == " + expectedExpression
			if !wholeCollection && len(expected) == 0 {
				condition = "length(" + expression + ") == 0"
			}
			fmt.Fprintf(&out, "\n  assert {\n    condition     = %s\n    error_message = %s\n  }\n",
				condition,
				hclStringLiteral(fmt.Sprintf("%s must equal the requested %s.", expression, assertion.collectionKind.name())),
			)
			continue
		}
		if !assertion.collection {
			expected, err := renderAssertionValue(assertion)
			if err != nil {
				return "", err
			}
			message := fmt.Sprintf("%s must match the requested binding.", expression)
			if assertion.kind == assertionReference {
				message = fmt.Sprintf("%s must reference %s.%s.", expression, assertion.reference.resource, assertion.reference.attribute)
			}
			fmt.Fprintf(&out, "\n  assert {\n    condition     = %s == %s\n    error_message = %s\n  }\n",
				expression, expected, hclStringLiteral(message))
			index++
			continue
		}

		var conditions []string
		var expected []string
		for index < len(spec.assertions) &&
			spec.assertions[index].collection &&
			renderPath(spec.assertions[index].path) == expression {
			if spec.assertions[index].kind != assertionCountOnly {
				value, err := renderAssertionValue(spec.assertions[index])
				if err != nil {
					return "", err
				}
				expected = append(expected, value)
			}
			index++
		}
		conditions = append(conditions, fmt.Sprintf("length(%s) == %d", expression, assertion.collectionCount))
		for _, id := range expected {
			conditions = append(conditions, fmt.Sprintf("contains(%s, %s)", expression, id))
		}
		fmt.Fprintf(&out, "\n  assert {\n    condition     = %s\n    error_message = %s\n  }\n",
			strings.Join(conditions, " && "),
			hclStringLiteral(fmt.Sprintf("%s must contain exactly %d requested element(s).", expression, assertion.collectionCount)))
	}
	out.WriteString("}\n")
	return out.String(), nil
}

func renderAssertionValue(assertion assertion) (string, error) {
	var expected string
	switch assertion.kind {
	case assertionReference:
		return hclStringLiteral(mockID(assertion.reference.resource)), nil
	case assertionVariable:
		expected = "var." + assertion.variable
	case assertionLiteral:
		switch value := assertion.literal.(type) {
		case string:
			expected = hclStringLiteral(value)
		case json.Number:
			expected = value.String()
		case bool:
			expected = strconv.FormatBool(value)
		case nil:
			return "null", nil
		default:
			return "", fmt.Errorf("unsupported collection literal %T", value)
		}
	case assertionCountOnly:
		return "", fmt.Errorf("count-only assertion has no collection member")
	default:
		return "", fmt.Errorf("unsupported collection assertion kind %d", assertion.kind)
	}
	if assertion.scalarType != "" {
		// Match the conversion Terraform applies to configured provider attributes.
		expected = "to" + assertion.scalarType + "(" + expected + ")"
	}
	return expected, nil
}

func renderCollectionLiteral(kind valueCollectionKind, expected []string) string {
	collection := "[" + strings.Join(expected, ", ") + "]"
	switch kind {
	case collectionList:
		return "tolist(" + collection + ")"
	case collectionSet:
		return "toset(" + collection + ")"
	default:
		return collection
	}
}

func hclStringLiteral(value string) string {
	return string(hclwrite.TokensForValue(cty.StringVal(value)).Bytes())
}

func countResourceReferences(assertions []assertion) int {
	count := 0
	for _, assertion := range assertions {
		if assertion.kind == assertionReference {
			count++
		}
	}
	return count
}

func renderPath(path []pathPart) string {
	if len(path) < 2 {
		return ""
	}
	expression := path[0].name + "." + path[1].name
	for index, part := range path[2:] {
		if part.set {
			collection := expression + "." + part.name
			remainder := path[3+index:]
			var item strings.Builder
			item.WriteString("item")
			for _, child := range remainder {
				appendPathPart(&item, child)
			}
			return fmt.Sprintf("[for item in %s : %s]", collection, item.String())
		}
		var segment strings.Builder
		appendPathPart(&segment, part)
		expression += segment.String()
	}
	return expression
}

func appendPathPart(out *strings.Builder, part pathPart) {
	if part.indexOnly {
		fmt.Fprintf(out, "[%d]", part.index)
		return
	}
	if part.mapKey && !logicalIDPattern.MatchString(part.name) {
		out.WriteString("[")
		out.WriteString(strconv.Quote(part.name))
		out.WriteString("]")
		return
	}
	out.WriteByte('.')
	out.WriteString(part.name)
	if part.hasIndex {
		fmt.Fprintf(out, "[%d]", part.index)
	}
}

func mockVariableValue(kind, name string) string {
	switch kind {
	case "number":
		return "1"
	case "bool":
		return "true"
	case "list(string)":
		return "[" + hclStringLiteral("mock-"+name+"-1") + "]"
	case "set(string)":
		return "toset([" + hclStringLiteral("mock-"+name+"-1") + "])"
	case "map(string)":
		return "{}"
	default:
		return hclStringLiteral("mock-" + name)
	}
}

func mockID(logicalID string) string {
	return "mock-" + logicalID + "-id"
}

func renderReadme(spec resolvedSpec) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "# %s\n\n", spec.Name)
	out.WriteString("The deployment configuration targets Terraform 0.12.31 and HCS Provider 2.4.29. For deployment, use your approved Terraform 0.12.31 and unpack the matching HCS Provider ZIP from the Skill bundle into a local plugin directory. Initialize with `terraform init -plugin-dir=<plugin-directory>` and review the plan in the target HCS environment.\n\n")
	out.WriteString("Offline validation uses the bundled Terraform 1.17.1. The validator adapts the Terraform and Provider declarations in a temporary copy. The generated test uses the local HCS mock provider and `command = plan`. The lock file and mock test support this verification workflow.\n\n")
	if len(spec.Variables) != 0 {
		out.WriteString("## Inputs\n\n")
		for _, name := range slices.Sorted(maps.Keys(spec.Variables)) {
			variable := spec.Variables[name]
			fmt.Fprintf(&out, "- `%s` (`%s`)", name, variable.Type)
			if variable.Description != "" {
				fmt.Fprintf(&out, ": %s", variable.Description)
			}
			out.WriteString("\n")
		}
		out.WriteString("\n")
	}
	out.WriteString("## Resources\n\n")
	for _, resource := range spec.Resources {
		fmt.Fprintf(&out, "- `%s` (`%s`)\n", resource.LogicalID, resource.Type)
	}
	out.WriteString("\n## Verification\n\nRun from this project directory with the package that generated it. The packaged executable locates its package root automatically.\n\n")
	out.WriteString("Linux:\n\n```sh\n<package-root>/bin/<platform>/hcs-tf validate --project . --out ./runs --json\n```\n\n")
	out.WriteString("Windows PowerShell:\n\n```powershell\n<package-root>\\bin\\<platform>\\hcs-tf.exe validate --project . --out ./runs --json\n```\n\n")
	out.WriteString("Mock plan success does not prove tenant permissions, quotas, available zones, image availability, or deployability. Review service limits and replace planned business inputs before a separately authorized real deployment.\n")
	return []byte(out.String())
}
