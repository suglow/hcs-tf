// Package generate turns a versioned HCS specification into a Terraform
// module and a self-contained mock-plan test.
package generate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"hcs-tf/internal/catalog"
)

const SchemaVersion = 1

var (
	logicalIDPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	variableTypes    = map[string]bool{
		"string":       true,
		"number":       true,
		"bool":         true,
		"list(string)": true,
		"set(string)":  true,
		"map(string)":  true,
	}
)

type Spec struct {
	SchemaVersion int                 `json:"schema_version"`
	Name          string              `json:"name"`
	Variables     map[string]Variable `json:"variables,omitempty"`
	Resources     []Resource          `json:"resources"`
}

type Variable struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

type Resource struct {
	LogicalID string                      `json:"logical_id"`
	Type      string                      `json:"type"`
	Arguments map[string]any              `json:"arguments"`
	Blocks    map[string][]map[string]any `json:"blocks,omitempty"`
}

type attributeSchema struct {
	Required bool            `json:"required"`
	Optional bool            `json:"optional"`
	Computed bool            `json:"computed"`
	Type     json.RawMessage `json:"type"`
}

type blockSchema struct {
	Attributes map[string]attributeSchema `json:"attributes"`
	BlockTypes map[string]blockTypeSchema `json:"block_types"`
}

type blockTypeSchema struct {
	Block    blockSchema `json:"block"`
	Nesting  string      `json:"nesting_mode"`
	MinItems int         `json:"min_items"`
	MaxItems int         `json:"max_items"`
}

type resourceSchema struct {
	Block blockSchema `json:"block"`
}

type reference struct {
	resource  string
	attribute string
}

type assertionKind int

const (
	assertionReference assertionKind = iota
	assertionVariable
	assertionLiteral
	assertionCountOnly
)

type valueCollectionKind int

const (
	collectionNone valueCollectionKind = iota
	collectionList
	collectionSet
)

type assertion struct {
	resource        Resource
	path            []pathPart
	kind            assertionKind
	reference       reference
	variable        string
	scalarType      string
	literal         any
	collection      bool
	collectionKind  valueCollectionKind
	wholeCollection bool
	collectionCount int
}

type pathPart struct {
	name      string
	index     int
	hasIndex  bool
	set       bool
	mapKey    bool
	indexOnly bool
}

type resolvedSpec struct {
	Spec
	assertions []assertion
	schemas    map[string]resourceSchema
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
	if spec.SchemaVersion != SchemaVersion {
		return result, fmt.Errorf("unsupported spec schema_version %d (expected %d)", spec.SchemaVersion, SchemaVersion)
	}
	if strings.TrimSpace(spec.Name) == "" {
		return result, fmt.Errorf("spec name is required")
	}
	if len(spec.Resources) == 0 {
		return result, fmt.Errorf("spec must contain at least one resource")
	}

	var problems []error
	for _, name := range slices.Sorted(maps.Keys(spec.Variables)) {
		variable := spec.Variables[name]
		if !logicalIDPattern.MatchString(name) {
			problems = append(problems, fmt.Errorf("variable %q must be an HCL identifier", name))
		}
		if !variableTypes[variable.Type] {
			problems = append(problems, fmt.Errorf("variable %s has unsupported type %q", name, variable.Type))
		}
	}

	result = resolvedSpec{
		Spec:    spec,
		schemas: map[string]resourceSchema{},
	}
	resources := map[string]Resource{}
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
		result.schemas[resource.LogicalID] = schema
		result.Spec.Resources[i] = resource
	}

	for i, resource := range result.Resources {
		if resources[resource.LogicalID].LogicalID == "" {
			continue
		}
		schema := result.schemas[resource.LogicalID]
		prefix := fmt.Sprintf("resources[%d]", i)
		if err := validateArguments(prefix, resource.Arguments, schema.Block.Attributes); err != nil {
			problems = append(problems, err)
		}
		// Provider 2.4.29 exposes these as optional/computed in the schema,
		// but ECS creation calls getFlavor and requires an effective ID.
		if _, hasFlavor := schema.Block.Attributes["flavor_id"]; resource.Type == "hcs_ecs_compute_instance" && hasFlavor &&
			!hasFlavorInput(resource.Arguments) {
			problems = append(problems, fmt.Errorf("%s.arguments.flavor_id is required for ECS creation (flavor_name also accepts the ECS flavor ID)", prefix))
		}
		refs, err := collectAttributeAssertions(
			resource,
			[]pathPart{{name: resource.Type}, {name: resource.LogicalID}},
			resource.Arguments,
			schema.Block.Attributes,
			spec.Variables,
			resources,
			result.schemas,
		)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s.arguments: %w", prefix, err))
		}
		result.assertions = append(result.assertions, refs...)
		if err := validateBlocks(prefix, resource, schema.Block.BlockTypes, spec.Variables, resources, result.schemas, &result.assertions); err != nil {
			problems = append(problems, err)
		}
	}
	if len(problems) != 0 {
		return resolvedSpec{}, errors.Join(problems...)
	}
	return result, nil
}

func hasFlavorInput(arguments map[string]any) bool {
	value := arguments["flavor_id"]
	if value == nil || value == "" {
		value = arguments["flavor_name"]
	}
	if literal, ok := value.(string); ok {
		return strings.TrimSpace(literal) != ""
	}
	_, variable, varErr := parseVariable(value)
	_, reference, refErr := parseReference(value)
	return variable && varErr == nil || reference && refErr == nil
}

func validateArguments(prefix string, arguments map[string]any, schemas map[string]attributeSchema) error {
	var problems []error
	for _, name := range slices.Sorted(maps.Keys(arguments)) {
		attribute, exists := schemas[name]
		if !exists {
			problems = append(problems, fmt.Errorf("%s.arguments.%s is not a schema attribute", prefix, name))
			continue
		}
		if !attribute.Required && !attribute.Optional {
			problems = append(problems, fmt.Errorf("%s.arguments.%s is computed-only and cannot be set", prefix, name))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(schemas)) {
		if schemas[name].Required && arguments[name] == nil {
			problems = append(problems, fmt.Errorf("%s.arguments.%s is required", prefix, name))
		}
	}
	return errors.Join(problems...)
}

func validateBlocks(prefix string, resource Resource, schemas map[string]blockTypeSchema, variables map[string]Variable, resources map[string]Resource, resourceSchemas map[string]resourceSchema, assertions *[]assertion) error {
	var problems []error
	for _, name := range slices.Sorted(maps.Keys(resource.Blocks)) {
		schema, exists := schemas[name]
		if !exists {
			problems = append(problems, fmt.Errorf("%s.blocks.%s is not a top-level block of %s", prefix, name, resource.Type))
			continue
		}
		blocks := resource.Blocks[name]
		if schema.MinItems > 0 && len(blocks) < schema.MinItems {
			problems = append(problems, fmt.Errorf("%s.blocks.%s requires at least %d item(s)", prefix, name, schema.MinItems))
		}
		if schema.MaxItems > 0 && len(blocks) > schema.MaxItems {
			problems = append(problems, fmt.Errorf("%s.blocks.%s allows at most %d item(s)", prefix, name, schema.MaxItems))
		}
		if schema.Nesting == "single" && len(blocks) > 1 {
			problems = append(problems, fmt.Errorf("%s.blocks.%s allows one item", prefix, name))
		}
		for index, block := range blocks {
			blockPrefix := fmt.Sprintf("%s.blocks.%s[%d]", prefix, name, index)
			if err := validateArguments(blockPrefix, block, schema.Block.Attributes); err != nil {
				problems = append(problems, err)
			}
			blockPath := pathPart{name: name}
			switch schema.Nesting {
			case "list":
				blockPath.index = index
				blockPath.hasIndex = true
			case "set":
				blockPath.set = true
			}
			path := []pathPart{
				{name: resource.Type},
				{name: resource.LogicalID},
				blockPath,
			}
			collected, err := collectAttributeAssertions(
				resource,
				path,
				block,
				schema.Block.Attributes,
				variables,
				resources,
				resourceSchemas,
			)
			if err != nil {
				problems = append(problems, fmt.Errorf("%s: %w", blockPrefix, err))
			}
			if schema.Nesting == "set" {
				for refIndex := range collected {
					collected[refIndex].collection = true
					collected[refIndex].collectionCount = len(blocks)
				}
			}
			*assertions = append(*assertions, collected...)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(schemas)) {
		schema := schemas[name]
		if schema.MinItems > 0 && len(resource.Blocks[name]) < schema.MinItems {
			message := fmt.Sprintf("%s.blocks.%s requires at least %d item(s)", prefix, name, schema.MinItems)
			duplicate := false
			for _, problem := range problems {
				if problem.Error() == message {
					duplicate = true
					break
				}
			}
			if !duplicate {
				problems = append(problems, errors.New(message))
			}
		}
	}
	return errors.Join(problems...)
}

func collectAttributeAssertions(
	resource Resource,
	basePath []pathPart,
	values map[string]any,
	attributes map[string]attributeSchema,
	variables map[string]Variable,
	resources map[string]Resource,
	schemas map[string]resourceSchema,
) ([]assertion, error) {
	var assertions []assertion
	for _, name := range slices.Sorted(maps.Keys(values)) {
		path := append(slices.Clone(basePath), pathPart{name: name})
		collected, err := collectValueAssertions(
			resource,
			path,
			values[name],
			attributes[name],
			variables,
			resources,
			schemas,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		assertions = append(assertions, collected...)
	}
	return assertions, nil
}

func collectValueAssertions(
	resource Resource,
	path []pathPart,
	value any,
	attribute attributeSchema,
	variables map[string]Variable,
	resources map[string]Resource,
	schemas map[string]resourceSchema,
) ([]assertion, error) {
	collectionKind := attribute.stringCollectionKind()
	scalarType := attribute.scalarType()
	if name, ok, err := parseVariable(value); err != nil {
		return nil, err
	} else if ok {
		variable, exists := variables[name]
		if !exists {
			return nil, fmt.Errorf("reference to unknown variable %q", name)
		}
		if collectionKind != collectionNone && variableCollectionKind(variable) != collectionKind {
			return nil, fmt.Errorf(
				"variable %q has type %s but this attribute requires %s",
				name,
				variable.Type,
				collectionKind.name(),
			)
		}
		if collectionKind != collectionNone || scalarType != "" {
			return []assertion{{
				resource:        resource,
				path:            path,
				kind:            assertionVariable,
				variable:        name,
				scalarType:      scalarType,
				collection:      collectionKind != collectionNone,
				collectionKind:  collectionKind,
				wholeCollection: collectionKind != collectionNone,
			}}, nil
		}
		return nil, nil
	}
	if ref, ok, err := parseReference(value); err != nil {
		return nil, err
	} else if ok {
		if problems := validateReference(ref, resources, schemas); len(problems) != 0 {
			return nil, errors.Join(problems...)
		}
		return []assertion{{
			resource:  resource,
			path:      path,
			kind:      assertionReference,
			reference: ref,
		}}, nil
	}
	switch typed := value.(type) {
	case map[string]any:
		var assertions []assertion
		for _, name := range slices.Sorted(maps.Keys(typed)) {
			childPath := append(slices.Clone(path), pathPart{name: name, mapKey: true})
			collected, err := collectValueAssertions(resource, childPath, typed[name], attributeSchema{}, variables, resources, schemas)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			assertions = append(assertions, collected...)
		}
		return assertions, nil
	case []any:
		if collectionKind != collectionNone && len(typed) == 1 {
			if name, ok, err := parseVariable(typed[0]); err != nil {
				return nil, fmt.Errorf("item 0: %w", err)
			} else if ok {
				variable, exists := variables[name]
				if !exists {
					return nil, fmt.Errorf("item 0: reference to unknown variable %q", name)
				}
				if variableCollectionKind(variable) == collectionKind {
					return []assertion{{
						resource:        resource,
						path:            path,
						kind:            assertionVariable,
						variable:        name,
						collection:      true,
						collectionKind:  collectionKind,
						wholeCollection: true,
					}}, nil
				}
				if variableCollectionKind(variable) != collectionNone {
					return nil, fmt.Errorf(
						"item 0: variable %q has type %s but collection members require string",
						name,
						variable.Type,
					)
				}
			}
		}
		if len(typed) == 0 {
			return []assertion{{
				resource:        resource,
				path:            path,
				kind:            assertionCountOnly,
				collection:      true,
				collectionKind:  collectionKind,
				collectionCount: 0,
			}}, nil
		}
		var assertions []assertion
		for i, item := range typed {
			if name, ok, err := parseVariable(item); err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			} else if ok {
				variable, exists := variables[name]
				if !exists {
					return nil, fmt.Errorf("item %d: reference to unknown variable %q", i, name)
				}
				if collectionKind != collectionNone && variableCollectionKind(variable) != collectionNone {
					return nil, fmt.Errorf(
						"item %d: variable %q has collection type %s but collection members require string",
						i,
						name,
						variable.Type,
					)
				}
				assertions = append(assertions, assertion{
					resource:        resource,
					path:            path,
					kind:            assertionVariable,
					variable:        name,
					collection:      true,
					collectionKind:  collectionKind,
					collectionCount: len(typed),
				})
				continue
			}
			if ref, ok, err := parseReference(item); err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			} else if ok {
				if problems := validateReference(ref, resources, schemas); len(problems) != 0 {
					return nil, fmt.Errorf("item %d: %w", i, errors.Join(problems...))
				}
				assertions = append(assertions, assertion{
					resource:        resource,
					path:            path,
					kind:            assertionReference,
					reference:       ref,
					collection:      true,
					collectionKind:  collectionKind,
					collectionCount: len(typed),
				})
				continue
			}
			switch item.(type) {
			case nil, string, json.Number, bool:
				assertions = append(assertions, assertion{
					resource:        resource,
					path:            path,
					kind:            assertionLiteral,
					literal:         item,
					collection:      true,
					collectionKind:  collectionKind,
					collectionCount: len(typed),
				})
				continue
			}
			childPath := append(slices.Clone(path), pathPart{index: i, hasIndex: true, indexOnly: true})
			collected, err := collectValueAssertions(resource, childPath, item, attributeSchema{}, variables, resources, schemas)
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			assertions = append(assertions, collected...)
		}
		return assertions, nil
	}
	if value != nil && scalarType != "" {
		return []assertion{{resource: resource, path: path, kind: assertionLiteral, literal: value, scalarType: scalarType}}, nil
	}
	return nil, nil
}

func (s attributeSchema) scalarType() string {
	switch string(s.Type) {
	case `"string"`:
		return "string"
	case `"number"`:
		return "number"
	case `"bool"`:
		return "bool"
	default:
		return ""
	}
}

func (s attributeSchema) stringCollectionKind() valueCollectionKind {
	if len(s.Type) == 0 {
		return collectionNone
	}
	var primitive string
	if json.Unmarshal(s.Type, &primitive) == nil {
		return collectionNone
	}
	var parts []json.RawMessage
	if json.Unmarshal(s.Type, &parts) != nil || len(parts) != 2 {
		return collectionNone
	}
	var collection, element string
	if json.Unmarshal(parts[0], &collection) != nil || json.Unmarshal(parts[1], &element) != nil || element != "string" {
		return collectionNone
	}
	switch collection {
	case "list":
		return collectionList
	case "set":
		return collectionSet
	default:
		return collectionNone
	}
}

func variableCollectionKind(variable Variable) valueCollectionKind {
	switch variable.Type {
	case "list(string)":
		return collectionList
	case "set(string)":
		return collectionSet
	default:
		return collectionNone
	}
}

func (kind valueCollectionKind) name() string {
	switch kind {
	case collectionList:
		return "list(string)"
	case collectionSet:
		return "set(string)"
	default:
		return "a scalar value"
	}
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
	if ref.attribute != "id" {
		return []error{fmt.Errorf("reference to %s.%s is unsupported in schema_version 1 (only .id is supported)", ref.resource, ref.attribute)}
	}
	return nil
}

func parseReference(value any) (reference, bool, error) {
	text, found, err := parseReferenceObject(value, "$ref")
	if err != nil || !found {
		return reference{}, found, err
	}
	parts := strings.Split(text, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return reference{}, false, fmt.Errorf(`invalid $ref %q: expected "resource.attribute"`, text)
	}
	return reference{resource: parts[0], attribute: parts[1]}, true, nil
}

func parseVariable(value any) (string, bool, error) {
	text, found, err := parseReferenceObject(value, "$var")
	if err != nil || !found {
		return "", found, err
	}
	if !logicalIDPattern.MatchString(text) {
		return "", false, fmt.Errorf("invalid $var %q: expected a variable identifier", text)
	}
	return text, true, nil
}

func parseReferenceObject(value any, marker string) (string, bool, error) {
	object, ok := value.(map[string]any)
	if !ok {
		return "", false, nil
	}
	raw, found := object[marker]
	if !found {
		return "", false, nil
	}
	if len(object) != 1 {
		return "", false, fmt.Errorf("invalid %s: expected only the %s member", marker, marker)
	}
	text, ok := raw.(string)
	if !ok {
		return "", false, fmt.Errorf("invalid %s: expected a string value", marker)
	}
	return text, true, nil
}

func (spec resolvedSpec) resourceByID(id string) Resource {
	for _, resource := range spec.Resources {
		if resource.LogicalID == id {
			return resource
		}
	}
	return Resource{}
}
