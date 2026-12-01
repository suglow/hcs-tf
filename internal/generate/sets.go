package generate

import (
	"encoding/json"
	"maps"
	"slices"

	"hcs-tf/internal/catalog"
)

// NormalizeStringSets copies the spec with unordered string-set arguments
// written in canonical order. Ordered lists keep their original values.
func NormalizeStringSets(c catalog.Catalog, spec Spec) (Spec, error) {
	spec.Resources = slices.Clone(spec.Resources)
	for index, resource := range spec.Resources {
		raw, ok := c.Resources[resource.Type]
		if !ok {
			continue
		}
		var schema resourceSchema
		if err := json.Unmarshal(raw, &schema); err != nil {
			return Spec{}, err
		}
		var err error
		resource.Arguments, err = normalizeSetArguments(resource.Arguments, schema.Block.Attributes, spec.Variables)
		if err != nil {
			return Spec{}, err
		}
		resource.Blocks = maps.Clone(resource.Blocks)
		for name, entries := range resource.Blocks {
			attributes := schema.Block.BlockTypes[name].Block.Attributes
			blocks := slices.Clone(entries)
			for i, args := range blocks {
				blocks[i], err = normalizeSetArguments(args, attributes, spec.Variables)
				if err != nil {
					return Spec{}, err
				}
			}
			resource.Blocks[name] = blocks
		}
		spec.Resources[index] = resource
	}
	return spec, nil
}

func normalizeSetArguments(args map[string]any, attributes map[string]attributeSchema, variables map[string]Variable) (map[string]any, error) {
	normalized := maps.Clone(args)
	for name, value := range args {
		items, isArray := value.([]any)
		if !isArray || attributes[name].stringCollectionKind() != collectionSet {
			continue
		}
		if len(items) == 1 {
			if variable, ok, _ := parseVariable(items[0]); ok && variableCollectionKind(variables[variable]) == collectionSet {
				normalized[name] = items[0]
				continue
			}
		}
		members := make(map[string]any, len(items))
		for _, item := range items {
			key, err := json.Marshal(item)
			if err != nil {
				return nil, err
			}
			members[string(key)] = item
		}
		sorted := make([]any, 0, len(members))
		for _, key := range slices.Sorted(maps.Keys(members)) {
			sorted = append(sorted, members[key])
		}
		normalized[name] = sorted
	}
	return normalized, nil
}
