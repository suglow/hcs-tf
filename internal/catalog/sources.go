package catalog

import "strings"

type Sources struct {
	Schema         string `json:"schema"`
	Archive        string `json:"archive,omitempty"`
	Documentation  string `json:"documentation,omitempty"`
	Implementation string `json:"implementation,omitempty"`
}

type Note struct {
	Field  string `json:"field"`
	Text   string `json:"text"`
	Source string `json:"source"`
}

// The schema covers all types. Source file mappings below cover the first
// generator scenarios and are checked against the tagged archive in tests.
func sourcesFor(name, kind string) (Sources, []Note) {
	group, docs, prefix := "resource_schemas", "resources", "resource_"
	if kind == "data-source" {
		group, docs, prefix = "data_source_schemas", "data-sources", "data_source_"
	}
	pointerAddress := strings.ReplaceAll(Address, "/", "~1")
	refs := Sources{Schema: "bundle/catalog/providers-schema.json#/provider_schemas/" + pointerAddress + "/" + group + "/" + name}
	service, stem := "vpc", name
	switch name {
	case "hcs_vpc", "hcs_vpc_subnet", "hcs_networking_secgroup", "hcs_networking_secgroup_rule":
	case "hcs_ecs_compute_instance":
		service, stem = "ecs", "hcs_compute_instance"
	default:
		return refs, nil
	}
	root := "terraform-provider-hcs-" + Version
	refs.Archive = "bundle/provider-source/" + root + ".tar.gz"
	refs.Documentation = root + "/docs/" + docs + "/" + strings.TrimPrefix(name, "hcs_") + ".md"
	refs.Implementation = root + "/huaweicloudstack/services/" + service + "/" + prefix + stem + ".go"
	if kind == "resource" {
		switch name {
		case "hcs_vpc_subnet":
			return refs, []Note{{"cidr", "The subnet CIDR must be within its VPC CIDR.", refs.Documentation}}
		case "hcs_networking_secgroup_rule":
			return refs, []Note{{"action", "Conflicts with port_range_min and port_range_max.", refs.Documentation}}
		case "hcs_ecs_compute_instance":
			return refs, []Note{{"security_groups", "Conflicts with security_group_ids.", refs.Implementation}}
		}
	}
	return refs, nil
}
