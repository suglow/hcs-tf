package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkDeliveryFixture(t *testing.T, files map[string]string, approved string, code int, reason string, checked int, options ...string) {
	t.Helper()
	project := t.TempDir()
	for name, data := range files {
		path := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	confirmed := filepath.Join(t.TempDir(), "confirmed.json")
	if err := os.WriteFile(confirmed, []byte(approved), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	got := run(append([]string{"inputs", "check", "--project", project, "--confirmed", confirmed, "--json"}, options...), &out)
	var result struct {
		Status, Stage, Reason string
		Checked               int
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	status := "passed"
	if code != 0 {
		status = "failed"
	}
	if got != code || result.Status != status || result.Stage != "inputs" || result.Reason != reason || (code == 0 && result.Checked != checked) {
		t.Fatalf("exit %d report %s", got, out.String())
	}
	if strings.Contains(out.String(), "secret-sentinel") {
		t.Fatalf("input content leaked: %s", out.String())
	}
}

func TestInputsChecksActualRootAndApprovedLiteralValues(t *testing.T) {
	files := map[string]string{
		"variables.tf": `variable "sites" { type = map(object({ id = string, enabled = bool, ports = list(number) })) }
variable "flags" { type = tuple([bool, number]) }
variable "optional_input" {
  type    = string
  default = "fallback"
}
`,
		"other.tf.json":              `{"variable":{"zones":{"type":"set(string)"}}}`,
		"Modules/child/variables.tf": `variable "child_only" { type = string }`,
		"terraform.tfvars.example":   `this is only an example`,
		"terraform.tfvars": `sites = {
  "blue" = { ports = [80,443], enabled = true, id = "secret-sentinel" }
  green  = { id = "green", enabled = false, ports = [] }
}
zones = ["west", "east"]
flags = [true, -1.5]
`,
	}
	checkDeliveryFixture(t, files, `{"flags":[true,-1.5],"sites":{"green":{"enabled":false,"ports":[],"id":"green"},"blue":{"id":"secret-sentinel","enabled":true,"ports":[80,443]}},"zones":["west","east"]}`, 0, "", 3, "--confirmed-defaults", writeGenerateSpec(t, `{"optional_input":"fallback"}`))
}

func TestInputsRejectsIncorrectHandOff(t *testing.T) {
	for _, tc := range []struct {
		name, declarations, assignments, approved, reason string
	}{
		{"swapped identical types", "variable \"vpc\" { type = string }\nvariable \"subnet\" { type = string }", "vpc = \"subnet-id\"\nsubnet = \"secret-sentinel\"", `{"vpc":"secret-sentinel","subnet":"subnet-id"}`, "value_mismatch"},
		{"placeholder", `variable "vpc" { type = string }`, `vpc = "<replace>"`, `{"vpc":"secret-sentinel"}`, "value_mismatch"},
		{"missing approved assignment despite default", `variable "vpc" { default = "fallback" }`, "", `{"vpc":"secret-sentinel"}`, "missing_assignment"},
		{"fabricated assignment", `variable "vpc" { type = string }`, `vpc = "secret-sentinel"`, "{}", "unapproved_assignment"},
		{"missing required input", `variable "vpc" { type = string }`, "", "{}", "missing_required"},
		{"null required input", `variable "vpc" { type = string }`, `vpc = null`, `{"vpc":null}`, "missing_required"},
		{"set discards duplicate elements", `variable "zones" { type = map(set(string)) }`, `zones = {blue = ["east","east"]}`, `{"zones":{"blue":["east","east"]}}`, "type_mismatch"},
		{"invalid default used to omit required input", `variable "vpc" { default = var.secret-sentinel }`, "", "{}", "invalid_declaration"},
		{"unknown root name", "", `vpc = "secret-sentinel"`, `{"vpc":"secret-sentinel"}`, "undeclared_variable"},
		{"wrong business key", `variable "net" { type = map(string) }`, `net = {wrong = "secret-sentinel"}`, `{"net":{"approved":"secret-sentinel"}}`, "value_mismatch"},
		{"reordered list", `variable "ports" { type = list(number) }`, `ports = [2,1]`, `{"ports":[1,2]}`, "value_mismatch"},
		{"numeric string", `variable "ports" { type = list(number) }`, `ports = ["1"]`, `{"ports":["1"]}`, "type_mismatch"},
		{"extra object field lost by Terraform", `variable "item" { type = object({id=string}) }`, `item = { id="ok", extra="secret-sentinel" }`, `{"item":{"id":"ok","extra":"secret-sentinel"}}`, "type_mismatch"},
		{"missing object field", `variable "item" { type = object({id=string}) }`, `item = {}`, `{"item":{}}`, "type_mismatch"},
		{"heterogeneous any list coerces element", `variable "items" { type = list(any) }`, `items = [true,"true"]`, `{"items":[true,"true"]}`, "type_mismatch"},
		{"reference", `variable "vpc" { type = string }`, `vpc = var.secret-sentinel`, `{"vpc":"secret-sentinel"}`, "nonliteral_assignment"},
		{"computed constant", `variable "ports" { type = list(number) }`, `ports = [40 + 40]`, `{"ports":[80]}`, "nonliteral_assignment"},
		{"dynamic map key", `variable "net" { type = map(number) }`, `net = { (true ? "ok" : "secret-sentinel") = 1 }`, `{"net":{"ok":1}}`, "nonliteral_assignment"},
		{"duplicate business key", `variable "net" { type = map(number) }`, `net = {blue=5,blue=1}`, `{"net":{"blue":1}}`, "nonliteral_assignment"},
		{"invalid tfvars syntax", `variable "vpc" { type = string }`, `vpc = "secret-sentinel`, `{"vpc":"ok"}`, "invalid_tfvars"},
		{"duplicate approved nested key", `variable "net" { type = map(number) }`, `net = {blue=1}`, `{"net":{"blue":5,"blue":1}}`, "invalid_confirmed"},
		{"trailing confirmed content", "", "", `{} {}`, "invalid_confirmed"},
		{"non-object confirmed", "", "", `["secret-sentinel"]`, "invalid_confirmed"},
		{"invalid variable type", `variable "vpc" { type = secret-sentinel }`, "", "{}", "invalid_declaration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkDeliveryFixture(t, map[string]string{"variables.tf": tc.declarations + "\n", "terraform.tfvars": tc.assignments + "\n"}, tc.approved, 1, tc.reason, 0)
		})
	}
}

func TestInputsAcceptsTerraform012LegacyTypesAndLiteralKeys(t *testing.T) {
	checkDeliveryFixture(t, map[string]string{
		"variables.tf": `variable "business_keys" { type = map }
variable "names" { type = list }
variable "site" { type = "string" }
variable "optional_value" { default = null }
`,
		"terraform.tfvars": `business_keys = { true = "on", false = "off", null = "unset" }
names = ["blue", "green"]
site = "local"
optional_value = null
`,
	}, `{"site":"local","names":["blue","green"],"business_keys":{"true":"on","false":"off","null":"unset"},"optional_value":null}`, 0, "", 4)
}

func TestInputsRequiresActualUnshadowedFile(t *testing.T) {
	for _, name := range []string{"terraform.tfvars.json", "later.auto.tfvars", "overrides.auto.tfvars.json"} {
		t.Run(name, func(t *testing.T) {
			checkDeliveryFixture(t, map[string]string{"terraform.tfvars": "", name: ""}, "{}", 1, "shadow_tfvars", 0)
		})
	}
	checkDeliveryFixture(t, map[string]string{"terraform.tfvars.example": "vpc = \"secret-sentinel\""}, "{}", 1, "missing_tfvars", 0)
}

func TestInputsRejectsShadowFileOnCaseInsensitiveFilesystem(t *testing.T) {
	// Terraform directly opens the fixed path terraform.tfvars.json. On a
	// case-insensitive filesystem that also opens this mixed-case spelling.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "probe"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "PROBE")); err != nil {
		t.Skip("case-sensitive filesystem")
	}
	checkDeliveryFixture(t, map[string]string{"terraform.tfvars": "", "Terraform.tfvars.JSON": "{}"}, "{}", 1, "shadow_tfvars", 0)
}
