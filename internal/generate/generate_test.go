package generate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hcs-tf/internal/catalog"
)

func testCatalog(t *testing.T, schemas map[string]string) catalog.Catalog {
	t.Helper()
	resources := make(map[string]json.RawMessage, len(schemas))
	for name, schema := range schemas {
		if !json.Valid([]byte(schema)) {
			t.Fatalf("%s schema is invalid JSON", name)
		}
		resources[name] = json.RawMessage(schema)
	}
	return catalog.Catalog{Resources: resources}
}

func collectionTestCatalog(t *testing.T) catalog.Catalog {
	t.Helper()
	return testCatalog(t, map[string]string{
		"hcs_networking_secgroup": `{
			"block": {
				"attributes": {
					"id": {"computed": true, "optional": true, "type": "string"},
					"name": {"required": true, "type": "string"}
				}
			}
		}`,
		"hcs_ecs_compute_instance": `{
			"block": {
				"attributes": {
					"id": {"computed": true, "optional": true, "type": "string"},
					"name": {"required": true, "type": "string"},
					"security_group_ids": {"optional": true, "type": ["set", "string"]}
				}
			}
		}`,
		"hcs_vpc": `{
			"block": {
				"attributes": {
					"cidr": {"required": true, "type": "string"},
					"id": {"computed": true, "optional": true, "type": "string"},
					"name": {"required": true, "type": "string"}
				}
			}
		}`,
		"hcs_vpc_subnet": `{
			"block": {
				"attributes": {
					"cidr": {"required": true, "type": "string"},
					"dns_list": {"optional": true, "type": ["list", "string"]},
					"gateway_ip": {"required": true, "type": "string"},
					"id": {"computed": true, "optional": true, "type": "string"},
					"name": {"required": true, "type": "string"},
					"vpc_id": {"required": true, "type": "string"}
				}
			}
		}`,
	})
}

func generateTestProject(t *testing.T, spec string) (Report, string) {
	t.Helper()
	decoded, err := Decode(strings.NewReader(spec))
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "project")
	report, err := Generate(collectionTestCatalog(t), decoded, output, []byte("# test lock\n"))
	if err != nil {
		t.Fatal(err)
	}
	return report, output
}

func readGeneratedTest(t *testing.T, output string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(output, "mock.tftest.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestGeneratedTestChecksWholeCollectionVariable(t *testing.T) {
	const spec = `{
		"schema_version": 1,
		"name": "whole-collection-variable",
		"variables": {
			"wanted_groups": {"type": "set(string)"}
		},
		"resources": [
			{
				"logical_id": "server",
				"type": "hcs_ecs_compute_instance",
				"arguments": {
					"name": "server",
					"security_group_ids": [{"$var": "wanted_groups"}]
				}
			}
		]
	}`
	_, output := generateTestProject(t, spec)
	main := readGeneratedFile(t, filepath.Join(output, "main.tf"))
	if !strings.Contains(main, "security_group_ids = var.wanted_groups") {
		t.Fatalf("whole collection variable was rendered as a nested collection:\n%s", main)
	}
	test := readGeneratedTest(t, output)
	if !strings.Contains(test, "hcs_ecs_compute_instance.server.security_group_ids == var.wanted_groups") {
		t.Fatalf("whole collection variable has no exact assertion:\n%s", test)
	}
}

func TestGeneratedTestComparesListCollectionsInOrder(t *testing.T) {
	const spec = `{
		"schema_version": 1,
		"name": "ordered-dns-list",
		"resources": [
			{
				"logical_id": "network",
				"type": "hcs_vpc",
				"arguments": {"name": "network", "cidr": "10.20.0.0/16"}
			},
			{
				"logical_id": "subnet",
				"type": "hcs_vpc_subnet",
				"arguments": {
					"name": "subnet",
					"cidr": "10.20.1.0/24",
					"gateway_ip": "10.20.1.1",
					"vpc_id": {"$ref": "network.id"},
					"dns_list": ["10.20.0.1", "10.20.0.2"]
				}
			}
		]
	}`
	_, output := generateTestProject(t, spec)
	test := readGeneratedTest(t, output)
	expected := `hcs_vpc_subnet.subnet.dns_list == tolist(["10.20.0.1", "10.20.0.2"])`
	if !strings.Contains(test, expected) {
		t.Fatalf("list assertion does not preserve order as %q:\n%s", expected, test)
	}
}

func TestGeneratedTestComparesSetCollectionsAsSets(t *testing.T) {
	const groupID = "11111111-1111-4111-8111-111111111111"
	const spec = `{
		"schema_version": 1,
		"name": "deduplicated-security-groups",
		"variables": {
			"existing_group": {"type": "string"}
		},
		"resources": [
			{
				"logical_id": "web",
				"type": "hcs_networking_secgroup",
				"arguments": {"name": "web"}
			},
			{
				"logical_id": "server",
				"type": "hcs_ecs_compute_instance",
				"arguments": {
					"name": "server",
					"security_group_ids": [
						{"$ref": "web.id"},
						"` + groupID + `",
						"` + groupID + `",
						{"$var": "existing_group"}
					]
				}
			}
		]
	}`
	_, output := generateTestProject(t, spec)
	test := readGeneratedTest(t, output)
	expected := `hcs_ecs_compute_instance.server.security_group_ids == toset(["mock-web-id", "` + groupID + `", var.existing_group])`
	if strings.Contains(test, "length(hcs_ecs_compute_instance.server.security_group_ids)") {
		t.Fatalf("set assertion still uses raw input length:\n%s", test)
	}
	if strings.Count(test, `"`+groupID+`"`) != 1 {
		t.Fatalf("duplicate set member was not normalized in the expectation:\n%s", test)
	}
	if !strings.Contains(test, expected) {
		t.Fatalf("set assertion does not compare evaluated sets as %q:\n%s", expected, test)
	}
}

func TestGeneratedTestEscapesTemplateLikeCollectionLiteral(t *testing.T) {
	const spec = `{
		"schema_version": 1,
		"name": "literal-template-text",
		"variables": {
			"zone": {"type": "string"}
		},
		"resources": [
			{
				"logical_id": "web",
				"type": "hcs_networking_secgroup",
				"arguments": {"name": {"$var": "zone"}}
			},
			{
				"logical_id": "server",
				"type": "hcs_ecs_compute_instance",
				"arguments": {
					"name": "server",
					"security_group_ids": ["edge-${zone}"]
				}
			}
		]
	}`
	_, output := generateTestProject(t, spec)
	test := readGeneratedTest(t, output)
	if !strings.Contains(test, `"edge-$${zone}"`) {
		t.Fatalf("template-like literal was not escaped for HCL evaluation:\n%s", test)
	}
}

func TestGenerateReferenceCountExcludesNonReferences(t *testing.T) {
	const spec = `{
		"schema_version": 1,
		"name": "reference-count",
		"variables": {
			"unused_input": {"type": "string"}
		},
		"resources": [
			{
				"logical_id": "network",
				"type": "hcs_vpc",
				"arguments": {"name": "network", "cidr": "10.30.0.0/16"}
			},
			{
				"logical_id": "subnet",
				"type": "hcs_vpc_subnet",
				"arguments": {
					"name": "subnet",
					"cidr": "10.30.1.0/24",
					"gateway_ip": "10.30.1.1",
					"vpc_id": {"$ref": "network.id"},
					"dns_list": ["10.30.0.1", "10.30.0.2"]
				}
			},
			{
				"logical_id": "server",
				"type": "hcs_ecs_compute_instance",
				"arguments": {"name": {"$var": "unused_input"}, "security_group_ids": []}
			}
		]
	}`
	report, _ := generateTestProject(t, spec)
	if report.ReferenceCount != 1 {
		t.Fatalf("reference count %d, want 1", report.ReferenceCount)
	}
}

func readGeneratedFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
