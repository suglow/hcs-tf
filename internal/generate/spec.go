// Package generate turns a versioned HCS specification into a Terraform
// module and a self-contained mock-plan test.
package generate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/zclconf/go-cty/cty"

	"hcs-tf/internal/catalog"
)

const SchemaVersion = 1

var logicalIDPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type Spec struct {
	SchemaVersion int        `json:"schema_version"`
	Name          string     `json:"name"`
	Resources     []Resource `json:"resources"`
}

type Resource struct {
	LogicalID string         `json:"logical_id"`
	Type      string         `json:"type"`
	Arguments map[string]any `json:"arguments"`
}

type reference struct {
	resource  string
	attribute string
}

type resourceSchema struct {
	Block struct {
		Attributes map[string]struct {
			Required bool `json:"required"`
			Optional bool `json:"optional"`
			Computed bool `json:"computed"`
		} `json:"attributes"`
		BlockTypes map[string]json.RawMessage `json:"block_types"`
	} `json:"block"`
}

type resolvedSpec struct {
	Spec
	references map[string]map[string]reference
}

func Decode(r io.Reader) (Spec, error) {
	var spec Spec
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if err := dec.Decode(&spec); err != nil {
		return Spec{}, fmt.Errorf("invalid spec JSON: %w", err)
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return Spec{}, fmt.Errorf("invalid spec JSON: expected one object")
	}
	return spec, nil
}

func resolve(spec Spec, c catalog.Catalog) (resolvedSpec, error) {
	var result resolvedSpec
	var problems []error
	if spec.SchemaVersion != SchemaVersion {
		return result, fmt.Errorf("unsupported spec schema_version %d (expected %d)", spec.SchemaVersion, SchemaVersion)
	}
	if strings.TrimSpace(spec.Name) == "" {
		return result, fmt.Errorf("spec name is required")
	}
	if len(spec.Resources) == 0 {
		return result, fmt.Errorf("spec must contain at least one resource")
	}

	result = resolvedSpec{Spec: spec, references: map[string]map[string]reference{}}
	resources := map[string]Resource{}
	schemas := map[string]resourceSchema{}
	for i, resource := range spec.Resources {
		prefix := fmt.Sprintf("resources[%d]", i)
		if !logicalIDPattern.MatchString(resource.LogicalID) {
			problems = append(problems, fmt.Errorf("%s.logical_id %q must be an HCL identifier", prefix, resource.LogicalID))
			continue
		}
		if _, exists := resources[resource.LogicalID]; exists {
			problems = append(problems, fmt.Errorf("%s.logical_id %q is duplicated", prefix, resource.LogicalID))
			continue
		}
		raw, exists := c.Resources[resource.Type]
		if !exists {
			problems = append(problems, fmt.Errorf("%s.type %q is not an HCS resource in 2.4.29", prefix, resource.Type))
			continue
		}
		var schema resourceSchema
		if err := json.Unmarshal(raw, &schema); err != nil {
			problems = append(problems, fmt.Errorf("%s.type %q has an unreadable schema: %w", prefix, resource.Type, err))
			continue
		}
		resources[resource.LogicalID] = resource
		schemas[resource.LogicalID] = schema
		result.references[resource.LogicalID] = map[string]reference{}
	}

	for i, resource := range spec.Resources {
		if resources[resource.LogicalID].LogicalID == "" {
			continue
		}
		schema := schemas[resource.LogicalID]
		for _, name := range slices.Sorted(mapsKeys(resource.Arguments)) {
			attribute, exists := schema.Block.Attributes[name]
			if !exists {
				problems = append(problems, fmt.Errorf("resources[%d].arguments.%s is not a top-level attribute of %s", i, name, resource.Type))
				continue
			}
			if !attribute.Required && !attribute.Optional {
				problems = append(problems, fmt.Errorf("resources[%d].arguments.%s is computed-only and cannot be set", i, name))
				continue
			}
			ref, isReference, referenceErr := parseReference(resource.Arguments[name])
			if referenceErr != nil {
				problems = append(problems, fmt.Errorf("resources[%d].arguments.%s: %w", i, name, referenceErr))
				continue
			}
			if isReference {
				problems = append(problems, validateReference(ref, resources, schemas)...)
				result.references[resource.LogicalID][name] = ref
			}
		}
		for name, attribute := range schema.Block.Attributes {
			if attribute.Required && resource.Arguments[name] == nil {
				problems = append(problems, fmt.Errorf("resources[%d].arguments.%s is required for %s", i, name, resource.Type))
			}
		}
	}
	if len(problems) != 0 {
		return resolvedSpec{}, errors.Join(problems...)
	}
	return result, nil
}

func validateReference(ref reference, resources map[string]Resource, schemas map[string]resourceSchema) []error {
	target, exists := resources[ref.resource]
	if !exists {
		return []error{fmt.Errorf("reference to unknown resource %q", ref.resource)}
	}
	schema := schemas[ref.resource]
	if _, exists := schema.Block.Attributes[ref.attribute]; !exists {
		return []error{fmt.Errorf("reference to unknown attribute %s.%s on %s", ref.resource, ref.attribute, target.Type)}
	}
	return nil
}

func asReference(value any) (reference, bool) {
	ref, ok, err := parseReference(value)
	if err != nil {
		return reference{}, false
	}
	return ref, ok
}

func parseReference(value any) (reference, bool, error) {
	object, ok := value.(map[string]any)
	if !ok {
		return reference{}, false, nil
	}
	raw, hasRef := object["$ref"]
	if !hasRef {
		return reference{}, false, nil
	}
	if len(object) != 1 {
		return reference{}, false, fmt.Errorf(`invalid $ref: expected {"$ref":"resource.attribute"}`)
	}
	text, ok := raw.(string)
	if !ok {
		return reference{}, false, fmt.Errorf(`invalid $ref: expected a string "resource.attribute"`)
	}
	parts := strings.Split(text, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return reference{}, false, fmt.Errorf(`invalid $ref %q: expected "resource.attribute"`, text)
	}
	return reference{resource: parts[0], attribute: parts[1]}, true, nil
}

func attributeValue(value any) (cty.Value, error) {
	if _, ok := asReference(value); ok {
		return cty.NilVal, fmt.Errorf("internal error: reference reached value conversion")
	}
	switch typed := value.(type) {
	case nil:
		return cty.NullVal(cty.DynamicPseudoType), nil
	case string:
		return cty.StringVal(typed), nil
	case bool:
		return cty.BoolVal(typed), nil
	case json.Number:
		if value, err := typed.Int64(); err == nil {
			return cty.NumberIntVal(value), nil
		}
		value, err := cty.ParseNumberVal(typed.String())
		if err != nil {
			return cty.NilVal, err
		}
		return value, nil
	case []any:
		values := make([]cty.Value, len(typed))
		for i, item := range typed {
			value, err := attributeValue(item)
			if err != nil {
				return cty.NilVal, err
			}
			values[i] = value
		}
		return cty.TupleVal(values), nil
	case map[string]any:
		values := make(map[string]cty.Value, len(typed))
		for name, item := range typed {
			value, err := attributeValue(item)
			if err != nil {
				return cty.NilVal, err
			}
			values[name] = value
		}
		return cty.ObjectVal(values), nil
	default:
		return cty.NilVal, fmt.Errorf("unsupported JSON value %T", value)
	}
}

func mapsKeys(values map[string]any) func(func(string) bool) {
	return func(yield func(string) bool) {
		keys := make([]string, 0, len(values))
		for key := range values {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			if !yield(key) {
				return
			}
		}
	}
}
