package main

import (
	"encoding/json"
	"flag"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	hcljson "github.com/hashicorp/hcl/v2/json"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

type inputCheckReport struct {
	networkReview
	SchemaVersion int    `json:"schema_version"`
	Status        string `json:"status"`
	Stage         string `json:"stage"`
	Checked       int    `json:"checked"`
	Reason        string `json:"reason,omitempty"`
	Variable      string `json:"variable,omitempty"`
}

func runInputs(args []string, out io.Writer) int {
	if len(args) > 0 && args[0] == "network" {
		return runNetworkReview(args[1:], out)
	}
	result := inputCheckReport{SchemaVersion: 1, Status: "failed", Stage: "usage", Reason: "invalid_arguments"}
	defer func() { json.NewEncoder(out).Encode(result) }()
	flags := flag.NewFlagSet("inputs check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	project := flags.String("project", "", "deployment root containing terraform.tfvars")
	confirmed := flags.String("confirmed", "", "separate approved JSON object of root assignments")
	defaults := flags.String("confirmed-defaults", "", "separate approved JSON object of adopted root defaults")
	flags.Bool("json", true, "emit JSON")
	if len(args) == 0 || args[0] != "check" || flags.Parse(args[1:]) != nil || flags.NArg() != 0 || *project == "" || *confirmed == "" {
		return 2
	}
	result.Stage = "inputs"
	result.Checked, result.Reason, result.Variable = checkProjectInputs(*project, *confirmed, *defaults, &result.networkReview)
	switch result.Reason {
	case "":
		result.Status = "passed"
		return 0
	case "unreadable_project", "unreadable_tfvars", "unreadable_confirmed", "unreadable_confirmed_defaults", "unreadable_config":
		return 2
	default:
		return 1
	}
}

type rootInput struct {
	constraint cty.Type
	required   bool
	fallback   cty.Value
}

func checkProjectInputs(project, confirmed, defaults string, review *networkReview) (checked int, reason, variable string) {
	entries, err := os.ReadDir(project)
	if err != nil {
		return 0, "unreadable_project", ""
	}
	// Terraform opens this fixed path directly, using the filesystem's case rules.
	if _, err := os.Stat(filepath.Join(project, "terraform.tfvars.json")); err == nil {
		return 0, "shadow_tfvars", ""
	} else if !os.IsNotExist(err) {
		return 0, "unreadable_tfvars", ""
	}
	decls := map[string]rootInput{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(name, ".auto.tfvars") || strings.HasSuffix(name, ".auto.tfvars.json") {
			return 0, "shadow_tfvars", ""
		}
		if strings.HasPrefix(name, ".") || !(strings.HasSuffix(name, ".tf") || strings.HasSuffix(name, ".tf.json")) {
			continue
		}
		if reason := readRootInputs(filepath.Join(project, name), decls); reason != "" {
			return 0, reason, ""
		}
	}
	path := filepath.Join(project, "terraform.tfvars")
	actualInfo, err := os.Stat(path)
	if os.IsNotExist(err) {
		return 0, "missing_tfvars", ""
	}
	if err != nil || !actualInfo.Mode().IsRegular() {
		return 0, "unreadable_tfvars", ""
	}
	confirmedInfo, err := os.Stat(confirmed)
	if err != nil || !confirmedInfo.Mode().IsRegular() {
		return 0, "unreadable_confirmed", ""
	}
	if os.SameFile(actualInfo, confirmedInfo) {
		return 0, "invalid_confirmed", ""
	}
	approved, err := readInputObject(confirmed)
	if err != nil {
		if _, ok := err.(*os.PathError); ok {
			return 0, "unreadable_confirmed", ""
		}
		return 0, "invalid_confirmed", ""
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, "unreadable_tfvars", ""
	}
	file, diags := hclsyntax.ParseConfig(raw, path, hcl.InitialPos)
	if diags.HasErrors() {
		return 0, "invalid_tfvars", ""
	}
	actual, diags := file.Body.JustAttributes()
	if diags.HasErrors() {
		return 0, "invalid_tfvars", ""
	}
	var approvedDefaults map[string]cty.Value
	if defaults != "" {
		info, err := os.Stat(defaults)
		if err != nil || !info.Mode().IsRegular() {
			return 0, "unreadable_confirmed_defaults", ""
		}
		if os.SameFile(info, actualInfo) || os.SameFile(info, confirmedInfo) {
			return 0, "invalid_confirmed_defaults", ""
		}
		approvedDefaults, err = readInputObject(defaults)
		if err != nil {
			if _, ok := err.(*os.PathError); ok {
				return 0, "unreadable_confirmed_defaults", ""
			}
			return 0, "invalid_confirmed_defaults", ""
		}
	}
	for _, name := range slices.Sorted(maps.Keys(approved)) {
		if _, declared := decls[name]; !declared {
			return 0, "undeclared_variable", ""
		}
		if actual[name] == nil {
			return 0, "missing_assignment", name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(actual)) {
		decl, declared := decls[name]
		if !declared {
			return 0, "undeclared_variable", ""
		}
		want, ok := approved[name]
		if !ok {
			return 0, "unapproved_assignment", name
		}
		expr := actual[name].Expr.(hclsyntax.Expression)
		if !isInputLiteral(expr) {
			return 0, "nonliteral_assignment", name
		}
		value, diags := expr.Value(nil)
		if diags.HasErrors() || !value.RawEquals(want) {
			return 0, "value_mismatch", name
		}
		if value.IsNull() && decl.required {
			return 0, "missing_required", name
		}
		converted, err := convert.Convert(value, decl.constraint)
		if err != nil || !preservesInputValue(value, converted) {
			return 0, "type_mismatch", name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(approvedDefaults)) {
		decl, ok := decls[name]
		if !ok || decl.required {
			return 0, "missing_default", name
		}
		if actual[name] != nil {
			return 0, "default_overridden", name
		}
		want := approvedDefaults[name]
		effective, err := convert.Convert(want, decl.constraint)
		if err != nil || !preservesInputValue(want, effective) || !decl.fallback.RawEquals(effective) {
			return 0, "default_mismatch", name
		}
		approved[name] = want
	}
	for _, name := range slices.Sorted(maps.Keys(decls)) {
		if actual[name] != nil {
			continue
		}
		if decls[name].required {
			return 0, "missing_required", name
		}
		if _, ok := approvedDefaults[name]; !ok {
			return 0, "unapproved_default", name
		}
	}
	review.inspect(approved)
	if len(review.Issues) > 0 {
		return len(actual), "invalid_network", review.Issues[0].Path
	}
	return len(actual), "", ""
}

func readRootInputs(path string, decls map[string]rootInput) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "unreadable_config"
	}
	var file *hcl.File
	var diags hcl.Diagnostics
	if strings.HasSuffix(path, ".json") {
		file, diags = hcljson.Parse(raw, path)
	} else {
		file, diags = hclsyntax.ParseConfig(raw, path, hcl.InitialPos)
	}
	if diags.HasErrors() {
		return "invalid_declaration"
	}
	blocks, _, diags := file.Body.PartialContent(&hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{{Type: "variable", LabelNames: []string{"name"}}},
	})
	if diags.HasErrors() {
		return "invalid_declaration"
	}
	for _, block := range blocks.Blocks {
		name := block.Labels[0]
		if _, exists := decls[name]; exists || !hclsyntax.ValidIdentifier(name) {
			return "invalid_declaration"
		}
		body, _, diags := block.Body.PartialContent(&hcl.BodySchema{
			Attributes: []hcl.AttributeSchema{{Name: "type"}, {Name: "default"}},
		})
		if diags.HasErrors() {
			return "invalid_declaration"
		}
		ty, valid := inputConstraint(body.Attributes["type"])
		if !valid {
			return "invalid_declaration"
		}
		fallback := body.Attributes["default"]
		defaultValue := cty.NilVal
		if fallback != nil {
			value, diags := fallback.Expr.Value(nil)
			if diags.HasErrors() {
				return "invalid_declaration"
			}
			converted, err := convert.Convert(value, ty)
			if err != nil {
				return "invalid_declaration"
			}
			defaultValue = converted
		}
		decls[name] = rootInput{constraint: ty, required: fallback == nil, fallback: defaultValue}
	}
	return ""
}

func inputConstraint(attr *hcl.Attribute) (cty.Type, bool) {
	if attr == nil {
		return cty.DynamicPseudoType, true
	}
	// Terraform 0.12 also accepts the legacy string, list and map spellings.
	keyword := hcl.ExprAsKeyword(attr.Expr)
	if literal, ok := attr.Expr.(*hclsyntax.TemplateExpr); ok && literal.IsStringLiteral() {
		v, _ := literal.Value(nil)
		keyword = v.AsString()
	}
	switch keyword {
	case "string":
		return cty.String, true
	case "list":
		return cty.List(cty.DynamicPseudoType), true
	case "map":
		return cty.Map(cty.DynamicPseudoType), true
	}
	ty, diags := typeexpr.TypeConstraint(attr.Expr)
	return ty, !diags.HasErrors()
}

// Check the expression before evaluating it. Terraform can evaluate constant
// arithmetic and conditional expressions without variables or functions.
func isInputLiteral(expr hclsyntax.Expression) bool {
	switch e := expr.(type) {
	case *hclsyntax.LiteralValueExpr:
		return true
	case *hclsyntax.TemplateExpr:
		return e.IsStringLiteral()
	case *hclsyntax.UnaryOpExpr:
		n, ok := e.Val.(*hclsyntax.LiteralValueExpr)
		return ok && e.Op == hclsyntax.OpNegate && n.Val.Type() == cty.Number
	case *hclsyntax.TupleConsExpr:
		for _, item := range e.Exprs {
			if !isInputLiteral(item) {
				return false
			}
		}
		return true
	case *hclsyntax.ObjectConsExpr:
		seen := map[string]bool{}
		for _, item := range e.Items {
			key := item.KeyExpr.(*hclsyntax.ObjectConsKeyExpr)
			if hcl.ExprAsKeyword(key) == "" && !isInputLiteral(key.Wrapped) {
				return false
			}
			v, diag := key.Value(nil)
			if diag.HasErrors() || v.Type() != cty.String || v.IsNull() || seen[v.AsString()] || !isInputLiteral(item.ValueExpr) {
				return false
			}
			seen[v.AsString()] = true
		}
		return true
	default:
		return false
	}
}

// Terraform converts tuples to collections and objects to maps. Accept those
// representations while rejecting primitive coercions and discarded fields.
func preservesInputValue(v, converted cty.Value) bool {
	if v.RawEquals(converted) || (v.IsNull() && converted.IsNull()) {
		return true
	}
	target := converted.Type()
	switch {
	case v.Type().IsObjectType() && (target.IsMapType() || target.IsObjectType()):
		fields := converted.AsValueMap()
		if len(fields) != v.LengthInt() {
			return false
		}
		for it := v.ElementIterator(); it.Next(); {
			key, value := it.Element()
			field, ok := fields[key.AsString()]
			if !ok || !preservesInputValue(value, field) {
				return false
			}
		}
		return true
	case v.Type().IsTupleType() && (target.IsListType() || target.IsSetType() || target.IsTupleType()):
		items := converted.AsValueSlice()
		if len(items) != v.LengthInt() {
			return false
		}
		for i, value := range v.AsValueSlice() {
			element := items[i]
			if target.IsSetType() {
				// Conversion may reorder a set. Identify this literal's element
				// by the same conversion, then check for discarded nested data.
				var err error
				element, err = convert.Convert(value, target.ElementType())
				if err != nil {
					return false
				}
			}
			if !preservesInputValue(value, element) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
