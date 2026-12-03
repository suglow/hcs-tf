package generate

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"

	"hcs-tf/internal/catalog"
)

// CheckApprovedConfiguration compares the declared fields and bindings after
// the mock plan. Equal synthetic values cannot prove equal bindings, and
// positive plan assertions do not cover newly introduced fields.
func CheckApprovedConfiguration(c catalog.Catalog, approved, candidate Spec) error {
	approved, err := NormalizeStringSets(c, approved)
	if err != nil {
		return err
	}
	candidate, err = NormalizeStringSets(c, candidate)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(approved.Variables)) {
		if approved.Variables[name].Type != candidate.Variables[name].Type {
			return fmt.Errorf("unapproved variable declaration change: var.%s", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(candidate.Variables)) {
		if _, exists := approved.Variables[name]; !exists {
			return fmt.Errorf("unapproved variable declaration: var.%s", name)
		}
	}
	resources := make(map[string]Resource, len(candidate.Resources))
	for _, resource := range candidate.Resources {
		resources[resource.Type+"."+resource.LogicalID] = resource
	}
	for _, want := range approved.Resources {
		address := want.Type + "." + want.LogicalID
		got, exists := resources[address]
		if !exists {
			return fmt.Errorf("missing approved resource: %s", address)
		}
		var schema resourceSchema
		if err := json.Unmarshal(c.Resources[want.Type], &schema); err != nil {
			return err
		}
		if path := changedArguments(want.Arguments, got.Arguments, schema.Block.Attributes); path != "" {
			return fmt.Errorf("unapproved configuration change: %s.%s", address, path)
		}
		for _, name := range slices.Sorted(maps.Keys(got.Blocks)) {
			if len(want.Blocks[name]) == 0 && len(got.Blocks[name]) > 0 {
				return fmt.Errorf("unapproved configuration block: %s.%s", address, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(want.Blocks)) {
			block := schema.Block.BlockTypes[name]
			if path := changedBlocks(name, want.Blocks[name], got.Blocks[name], block); path != "" {
				return fmt.Errorf("unapproved configuration change: %s.%s", address, path)
			}
		}
	}
	return nil
}

func changedArguments(want, got map[string]any, attributes map[string]attributeSchema) string {
	for _, name := range slices.Sorted(maps.Keys(want)) {
		value, exists := got[name]
		if !exists || !equalApprovedValue(want[name], value, attributes[name].scalarType()) {
			return name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(got)) {
		if _, exists := want[name]; !exists {
			return name
		}
	}
	return ""
}

func changedBlocks(name string, want, got []map[string]any, schema blockTypeSchema) string {
	if len(want) != len(got) {
		return name
	}
	matched := make([]bool, len(got))
	for i, expected := range want {
		if schema.Nesting != "set" {
			if changed := changedArguments(expected, got[i], schema.Block.Attributes); changed != "" {
				return fmt.Sprintf("%s[%d].%s", name, i, changed)
			}
			continue
		}
		found := false
		for j, actual := range got {
			if !matched[j] && changedArguments(expected, actual, schema.Block.Attributes) == "" {
				matched[j] = true
				found = true
				break
			}
		}
		if !found {
			return name
		}
	}
	return ""
}

func equalApprovedValue(want, got any, scalar string) bool {
	if reflect.DeepEqual(want, got) {
		return true
	}
	var target cty.Type
	switch scalar {
	case "number":
		target = cty.Number
	case "string":
		target = cty.String
	case "bool":
		target = cty.Bool
	default:
		return false
	}
	a, ok := approvedScalar(want, target)
	b, valid := approvedScalar(got, target)
	return ok && valid && a.RawEquals(b)
}

func approvedScalar(value any, target cty.Type) (cty.Value, bool) {
	var literal cty.Value
	switch typed := value.(type) {
	case string:
		literal = cty.StringVal(typed)
	case bool:
		literal = cty.BoolVal(typed)
	case json.Number:
		number, err := cty.ParseNumberVal(typed.String())
		if err != nil {
			return cty.NilVal, false
		}
		literal = number
	default:
		return cty.NilVal, false
	}
	result, err := convert.Convert(literal, target)
	return result, err == nil
}
