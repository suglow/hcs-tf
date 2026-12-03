# HCS Terraform spec v1

`schema_version` must be `1`. The top-level object accepts `name`, optional `variables`, and `resources`.

```json
{
  "schema_version": 1,
  "name": "service",
  "variables": {
    "image_id": {
      "type": "string",
      "description": "Approved image"
    }
  },
  "resources": [
    {
      "logical_id": "network",
      "type": "hcs_vpc",
      "arguments": {
        "name": "network",
        "cidr": "10.60.0.0/16"
      }
    },
    {
      "logical_id": "subnet",
      "type": "hcs_vpc_subnet",
      "arguments": {
        "name": "subnet",
        "cidr": "10.60.1.0/24",
        "gateway_ip": "10.60.1.1",
        "vpc_id": {
          "$ref": "network.id"
        }
      }
    },
    {
      "logical_id": "server",
      "type": "hcs_ecs_compute_instance",
      "arguments": {
        "name": "server",
        "flavor_id": "approved-flavor-id",
        "image_id": {
          "$var": "image_id"
        }
      },
      "blocks": {
        "network": [
          {
            "uuid": {
              "$ref": "subnet.id"
            }
          }
        ]
      }
    }
  ]
}
```

## Fields

| Field | Contract |
| --- | --- |
| `logical_id` | Unique HCL identifier. It determines the generated Terraform address and stable mock ID. |
| `type` | Exact HCS resource name from catalog v2.4.29. |
| `arguments` | Top-level attributes from the Provider Schema. Numbers use JSON numbers. Objects, lists, and maps use JSON containers. |
| `blocks` | Optional Provider Schema blocks keyed by block name. Each value is an array because Terraform `list`, `set`, and `single` blocks are emitted from entries. Required minimum and maximum counts follow the Schema. |
| `$ref` | `{"$ref":"<logical_id>.id"}`. It adds a Terraform reference and an assertion that detects a different resource association. References work in top-level attributes, object/map values, array elements, and nested block attributes. For a list or set of references, the assertion also checks membership count so extra elements fail. Schema v1 supports only `.id` references. |
| `$var` | `{"$var":"<variable-name>"}`. The generated Terraform variable is required unless the customer later adds a deliberate default. |

Supported variable types are `string`, `number`, `bool`, `list(string)`, `set(string)`, and `map(string)`.

For an ECS image lookup, the flat model can use a synthetic `$var` in offline tests. Build the actual IMS query and the ECS binding in the deployment module from the customer's confirmed filters. Test the actual binding and match count as described in [ECS image selection](image-selection.md); a passing flat mock alone covers only its input binding.

ECS creation requires a flavor ID. Supply a confirmed `flavor_id`, or use a string input for the result of an approved deployment-time lookup in the flat model. Provider 2.4.29 accepts `flavor_name` as an alias that still takes the flavor ID. The example's ID is for offline practice.

## Validation limits

The generator rejects unknown or computed-only attributes, missing required attributes, unknown blocks, missing required blocks, duplicate logical IDs, dangling references, malformed expressions, and unknown variables. Terraform `validate` and mock plan run after generation for Provider-level rules.

Generated tests use the default HCS `mock_provider`, `command = plan`, and per-resource plan overrides. They check references, configured string collections, and explicitly supplied string, number and boolean attributes against the confirmed literal or variable. Scalar comparisons use the Provider schema type, including Terraform's conversion of a numeric string to a number. Assertion paths follow Provider block nesting modes, including projections for `set` blocks. During repair, first generate and validate an acceptance test from the customer-confirmed specification, then copy that immutable assertion into every freshly generated candidate project. Use the packaged `repair` command described in the Skill.

## Suggested input questions

Use the [input confirmation workflow](input-confirmation.md) before building a deployment spec. A mock variable represents a test input. The customer's choice determines where the real deployment obtains the value.

- Is the referenced resource created here, supplied by its existing ID, or selected by a supported data source using confirmed filters?
- Which subnet should each ECS instance use?
- Which security groups should each ECS instance join?
- Are image, flavor, availability zone, disk, and CIDR values fixed or tenant inputs?
