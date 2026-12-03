package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/netip"
	"os"
	"slices"

	hcljson "github.com/hashicorp/hcl/v2/json"
	"github.com/zclconf/go-cty/cty"
)

type networkFinding struct {
	Rule    string `json:"rule"`
	Path    string `json:"path"`
	Related string `json:"related,omitempty"`
}

type networkReview struct {
	NetworkFields int              `json:"network_fields,omitempty"`
	Issues        []networkFinding `json:"issues,omitempty"`
	Pending       []networkFinding `json:"pending,omitempty"`
}

func readInputObject(path string) (map[string]cty.Value, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if json.Valid(raw) {
		expr, diags := hcljson.ParseExpression(raw, path)
		if !diags.HasErrors() {
			value, diags := expr.Value(nil)
			if !diags.HasErrors() && value.Type().IsObjectType() {
				fields := value.AsValueMap()
				if fields == nil {
					fields = make(map[string]cty.Value)
				}
				return fields, nil
			}
		}
	}
	return nil, errors.New("expected a JSON object with unique keys")
}

func runNetworkReview(args []string, out io.Writer) int {
	result := inputCheckReport{SchemaVersion: 1, Status: "failed", Stage: "network"}
	defer func() { json.NewEncoder(out).Encode(result) }()
	flags := flag.NewFlagSet("inputs network", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	path := flags.String("values", "", "offline JSON object of known network values")
	flags.Bool("json", true, "emit JSON")
	if flags.Parse(args) != nil || flags.NArg() != 0 || *path == "" {
		result.Reason = "invalid_arguments"
		return 2
	}
	fields, err := readInputObject(*path)
	if err != nil {
		if _, ok := err.(*os.PathError); ok {
			result.Reason = "unreadable_values"
			return 2
		}
		result.Reason = "invalid_values"
		return 1
	}
	result.inspect(fields)
	result.Checked = result.NetworkFields
	if len(result.Issues) > 0 {
		result.Reason = "invalid_network"
		return 1
	}
	if result.NetworkFields == 0 && len(result.Pending) == 0 {
		result.Pending = append(result.Pending, networkFinding{Rule: "no_network_fields"})
	}
	result.Status = "passed"
	if len(result.Pending) > 0 {
		result.Status = "pending"
	}
	return 0
}

func fieldPath(base, field string) string {
	if base == "" {
		return field
	}
	return base + "." + field
}

// Consume named network layouts only. Tenant IDs, arbitrary maps and labels
// are opaque. Callers can supply one normalized scope per actual VPC.
func (r *networkReview) inspect(fields map[string]cty.Value) {
	r.scope("", fields)
	vpc := fields["vpc"]
	if vpc != cty.NilVal && !vpc.IsNull() && vpc.Type().IsObjectType() && (vpc.Type().HasAttribute("vpc_cidr") || vpc.Type().HasAttribute("vpc_subnets")) {
		r.scope("vpc", vpc.AsValueMap())
		return
	}
	walkNetworkItems(vpc, "vpc", func(path string, item cty.Value) {
		if item.Type().IsObjectType() && !item.IsNull() {
			r.scope(path, item.AsValueMap())
		}
	})
}

func walkNetworkItems(collection cty.Value, path string, visit func(string, cty.Value)) bool {
	if collection == cty.NilVal || collection.IsNull() {
		return true
	}
	t := collection.Type()
	if !(t.IsTupleType() || t.IsListType() || t.IsObjectType() || t.IsMapType()) {
		return false
	}
	for it := collection.ElementIterator(); it.Next(); {
		key, val := it.Element()
		var index string
		if key.Type() == cty.String {
			index = fmt.Sprintf("[%q]", key.AsString())
		} else {
			index = "[" + key.AsBigFloat().Text('f', 0) + "]"
		}
		visit(path+index, val)
	}
	return true
}

type namedPrefix struct {
	path   string
	prefix netip.Prefix
}

func (r *networkReview) scope(base string, fields map[string]cty.Value) {
	var parents []namedPrefix
	addParent := func(path string, val cty.Value) {
		if p := r.prefix(path, val); p.IsValid() {
			parents = append(parents, namedPrefix{path, p})
		}
	}
	addParent(fieldPath(base, "vpc_cidr"), fields["vpc_cidr"])
	for _, key := range []string{"secondary_cidrs", "vpc_secondary_cidrs"} {
		val := fields[key]
		if val == cty.NilVal || val.IsNull() {
			continue
		}
		if !val.Type().IsTupleType() && !val.Type().IsListType() {
			r.Issues = append(r.Issues, networkFinding{Rule: "invalid_secondary_cidrs", Path: fieldPath(base, key)})
			continue
		}
		walkNetworkItems(val, fieldPath(base, key), addParent)
	}
	siblings := map[string][]namedPrefix{}
	check := func(path string, f map[string]cty.Value, cidrKey, group string, ranges []namedPrefix) {
		subnet := r.subnet(path, f, cidrKey, ranges)
		if group == "" || !subnet.prefix.IsValid() {
			return
		}
		for _, other := range siblings[group] {
			if other.prefix.Overlaps(subnet.prefix) {
				r.Issues = append(r.Issues, networkFinding{"subnet_overlap", subnet.path, other.path})
				break
			}
		}
		siblings[group] = append(siblings[group], subnet)
	}
	check(base, fields, "subnet_cidr", "parent", parents)
	for _, key := range []string{"vpc_subnets", "application_subnets"} {
		container := fieldPath(base, key)
		recognized := walkNetworkItems(fields[key], container, func(path string, item cty.Value) {
			if !item.Type().IsObjectType() || item.IsNull() {
				r.Pending = append(r.Pending, networkFinding{Rule: "unmapped_network_shape", Path: path})
				return
			}
			f := item.AsValueMap()
			cidrKey := "subnet_cidr"
			if key == "application_subnets" && f[cidrKey] == cty.NilVal {
				cidrKey = "cidr"
			}
			before := r.NetworkFields
			group, ranges := subnetScope(key, fields, f, parents)
			check(path, f, cidrKey, group, ranges)
			if before == r.NetworkFields {
				r.Pending = append(r.Pending, networkFinding{Rule: "subnet_range_unknown", Path: path})
			}
		})
		if !recognized {
			r.Pending = append(r.Pending, networkFinding{Rule: "unmapped_network_shape", Path: container})
		}
	}
}

// Only compare siblings within a shared VPC. A child binding takes
// precedence over containment inferred from the enclosing collection.
func subnetScope(collection string, parent, child map[string]cty.Value, ranges []namedPrefix) (string, []namedPrefix) {
	for _, key := range []string{"vpc_id", "existing_vpc_id", "vpc_key", "vpc_name"} {
		value := inputString(child[key])
		if value == "" {
			continue
		}
		if key == "existing_vpc_id" || key == "vpc_id" {
			if value != inputString(parent["existing_vpc_id"]) && value != inputString(parent["vpc_id"]) {
				return "id=" + value, nil
			}
		} else if value != inputString(parent[key]) {
			return key + "=" + value, nil
		}
	}
	if collection == "application_subnets" && len(ranges) == 0 && inputString(parent["vpc_id"]) == "" && inputString(parent["existing_vpc_id"]) == "" {
		return "", nil
	}
	return "parent", ranges
}

func inputString(val cty.Value) string {
	if val != cty.NilVal && !val.IsNull() && val.Type() == cty.String {
		return val.AsString()
	}
	return ""
}

func (r *networkReview) prefix(path string, value cty.Value) netip.Prefix {
	if value == cty.NilVal || value.IsNull() {
		return netip.Prefix{}
	}
	r.NetworkFields++
	p, err := netip.ParsePrefix(inputString(value))
	switch {
	case err != nil || !p.Addr().Is4():
		r.Issues = append(r.Issues, networkFinding{Rule: "invalid_ipv4_cidr", Path: path})
	case p != p.Masked():
		r.Issues = append(r.Issues, networkFinding{Rule: "cidr_has_host_bits", Path: path})
	default:
		return p
	}
	return netip.Prefix{}
}

func (r *networkReview) subnet(base string, fields map[string]cty.Value, cidrKey string, parents []namedPrefix) namedPrefix {
	path := fieldPath(base, cidrKey)
	p := r.prefix(path, fields[cidrKey])
	switch {
	case !p.IsValid():
	case p.Bits() > 28:
		r.Issues = append(r.Issues, networkFinding{Rule: "subnet_prefix_too_long", Path: path})
	case len(parents) == 0:
		r.Pending = append(r.Pending, networkFinding{Rule: "vpc_range_unknown", Path: path})
	case !slices.ContainsFunc(parents, func(parent namedPrefix) bool {
		return parent.prefix.Bits() <= p.Bits() && parent.prefix.Contains(p.Addr())
	}):
		r.Issues = append(r.Issues, networkFinding{"subnet_outside_vpc", path, parents[0].path})
	}
	for _, key := range []string{"gateway_ip", "subnet_gateway_ip"} {
		value := fields[key]
		if value == cty.NilVal || value.IsNull() {
			continue
		}
		r.NetworkFields++
		addr, err := netip.ParseAddr(inputString(value))
		gatewayPath := fieldPath(base, key)
		switch {
		case err != nil || !addr.Is4():
			r.Issues = append(r.Issues, networkFinding{Rule: "invalid_ipv4_gateway", Path: gatewayPath})
		case !p.IsValid():
			r.Pending = append(r.Pending, networkFinding{"subnet_range_unknown", gatewayPath, path})
		case !p.Contains(addr):
			r.Issues = append(r.Issues, networkFinding{"gateway_outside_subnet", gatewayPath, path})
		case addr == p.Addr() || !p.Contains(addr.Next()):
			r.Issues = append(r.Issues, networkFinding{"gateway_reserved", gatewayPath, path})
		}
	}
	return namedPrefix{path, p}
}
