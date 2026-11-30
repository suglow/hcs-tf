---
name: hcs-terraform
description: Use when an agent must turn HCS requirements or a v1 specification into Terraform and verify it offline with the self-contained HCS Provider 2.4.29 Skill package, especially when no Terraform, Provider, Go, Python, Docker, or HCS credentials are installed.
---

# HCS Terraform

Use the package's native `hcs-tf` executable for every deterministic operation. This workflow ends with a mock plan and a human-review package. Real deployment requires separate authorization.

## Establish the package

1. Select `bin/<os>_<arch>/hcs-tf`, adding `.exe` on Windows. The executable resolves the package root two levels above this directory.
2. Run `version --json` and `doctor --json`. Continue only when both exit codes are 0. Record the reported CLI version and platform. If the executable, runtime, or integrity check is missing, stop and report the precise path or component.
3. Use `--bundle <package-root>` only when deliberately running a development build outside the package, such as `dist/windows_amd64/hcs-tf.exe`. An explicit value always overrides executable-based discovery.

Do not install Terraform, the Provider, Go, Python, Docker, or credentials. Keep all generated projects and reports outside a read-only package directory.

## Model the request

Use `catalog show <type> --json` before relying on a resource name or field. Record each relationship and input as one of:

- supplied by the customer
- derived from supplied requirements
- unknown and requiring confirmation

Use `$var` for images, flavors, availability zones, and other tenant-specific values the customer has not fixed. Use `$ref` only for an intended resource-ID relationship. Read [the spec v1 reference](references/spec-v1.md) when constructing or repairing a spec.

Ask a concise question when a resource relationship or required tenant input cannot be derived. Continue with independent catalog inspection while waiting.

## Generate and validate

Generate into a fresh project directory:

```text
hcs-tf generate --spec <spec.json> --out <project-r1> --json
hcs-tf validate --project <project-r1> --out <runs> --json
```

Generation exit code 1 identifies a spec or generation error. Validation exit code 1 identifies a project or assertion failure. Exit code 2 identifies a usage, package, or runtime failure. A validation pass needs `"status":"passed"`, `"stage":"test"`, and `"passed"` equal to `"expected"`.

Keep the JSON stdout, `generation-report.json`, validation report, and stage outputs.

## Repair within the agreed bound

Allow at most three repair rounds. For each round:

1. Use the failing stage, file, line, resource address, and assertion from the diagnostics.
2. Change only the source `spec.json` when the intended design is known.
3. Generate into a new `project-rN` directory.
4. Run the complete `validate` command again.

Preserve intended references and assertions. A repaired project is complete only when the full validation command passes. Stop and hand off when the intended relationship is unknown, the same diagnostic repeats without a meaningful spec change, or round three still fails.

## Deliver

Return a compact handoff containing:

- status and project path
- exact `hcs-tf`, Terraform, Provider, host OS, and architecture
- commands and exit codes
- each repair diagnosis and spec change
- validation report path, expected/passing test counts, and remaining diagnostics
- supplied, derived, and unresolved inputs or relationships
- mock-plan scope and the assets requiring review before real deployment

State that tenant permissions, quotas, image and flavor availability, availability-zone capacity, network policy, and Terraform apply behavior remain outside a passing mock plan.
