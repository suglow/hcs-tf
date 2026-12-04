---
name: hcs-terraform
description: Generate and verify HCS Terraform offline, prepare a human deployment handoff, and diagnose manually returned Terraform results or logs in Chat. Use for HCS requirements, v1 specs, offline mock validation, and repairs after an execution failure. Includes HCS Provider 2.4.29 and the local validation runtime.
compatibility: Windows AMD64 or Linux AMD64. Requires local file access, native command execution, a writable project directory, and loopback access for offline verification.
---

# HCS Terraform

Use the package's native `hcs-tf` for catalog lookup, generation and validation of the flat model, and bounded repair. Deliver a modular deployment project for human execution. The human operates Terraform online and returns reviewed results manually. Keep the Agent and Skill offline.

For a first-time user who wants to follow an example in Chat, share the [Chinese walkthrough from request to deployment and repair](references/first-deployment.md).

When a user attaches Terraform execution results or logs in Chat, start with [online feedback and offline diagnosis](references/online-feedback.md). Read attachments as evidence. Match the delivery, diagnose the failure, and use the generation, validation and repair steps below when a code change is supported. Reading evidence can start before the runtime self-check.

## Establish the package

1. Use the directory containing this `SKILL.md` as the skill root. Select the binary for the environment that actually runs commands. Use `bin/windows_amd64/hcs-tf.exe` on Windows or `bin/linux_amd64/hcs-tf` on Linux and WSL. Invoke it by its absolute path in all commands below. Resolve `references/` and `examples/` from the same skill root.
2. Run `version --json` and `doctor --json` before executable generation and validation. Continue those steps when both exit codes are 0. Report the precise missing component if the check fails. Start clarifying the customer's inputs as soon as you read the request, including while runtime checks are pending.
3. Use `--bundle <package-root>` only when deliberately running a development build outside the package, such as `dist/windows_amd64/hcs-tf.exe`. An explicit value always overrides executable-based discovery.

Do not install Terraform, the Provider, Go, Python, Docker, or credentials. Keep all generated projects and reports outside a read-only package directory.

## Model the request

Start here for the first delivery and whenever the customer requests a change to the deployment after reviewing a diagram, even a single parameter. For a revision, read the original request, last approved scope and the customer's latest feedback together. Restate the resulting scope: which instances are created, reused or removed from the proposal, their bindings, input sources and affected dependencies. Carry forward confirmed facts that still apply; reopen decisions invalidated by the change. Use the previous delivery as the baseline and start a new revision with no generation authorization.

For architecture diagrams, natural language and mixed requests, follow the [input confirmation workflow](references/input-confirmation.md). Ask the customer in the same turn when you encounter a material missing value, unclear relationship or conflict. Record explicit facts once. Group related questions and continue independent catalog work. A placeholder variable, example value or mock value cannot resolve an open decision.

Whenever asking for a deployment value, explain in the same question what the parameter controls for this instance and what to return (ID, name, unit, range, etc.). For a value available in HCS, proactively offer **“教我在 HCS 界面查”** alongside supplying it directly and, when supported, having Terraform query it. For a design choice, offer to explain how to choose it. If the user already asks for help, give the guidance immediately. Follow [parameter explanations and HCS console lookup](references/parameter-help.md) for read-only steps, release-specific menus and what to do if the ID is hidden. Keep manual lookup and deployment-time lookup distinct and wait for confirmation.

As soon as a user supplies or changes a value, follow the [input plausibility checks](references/input-plausibility.md). Run the packaged `inputs network` on the known IPv4 values for each actual VPC binding before requesting approval. Check other inputs against their consuming fields, protocol, units and confirmed relationships. Point out each concrete conflict in Chat and ask for a corrected value or binding. Keep affected work pending until it is corrected. Distinguish facts that require the operator to check the target tenant.

Use `catalog show <type> --json` to verify resource fields. For an existing tenant resource, confirm whether the customer will supply its ID or have Terraform query it. Verify the chosen query with `catalog show <type> --kind data-source --json` and ask for conditions that identify the intended instance. For resources created together, confirm the instance and reference its output. Obtain explicit agreement on defaults and derivations. Read [the spec v1 reference](references/spec-v1.md) when constructing or repairing a spec.

For a Terraform delivery, read the required [Terraform output standard](references/terraform-output-standard.md) before designing the project. Confirm which resources to create or reuse, which values belong in deployment inputs, and any customer-specific Terraform or Provider installation requirements.

For each new ECS, resolve the flavor source before generation. A fixed flavor uses the confirmed ID. For a deployment-time lookup, use a string variable in the flat model and verify the actual result binding in the deployment module.

## Wait for the customer's generation instruction

Before **every** request for generation authorization, check the whole revision for completeness. Compare the request and diagram with the inventory, then check every instance against its required configuration, inputs, sources and bindings, including requirements introduced by a lookup or a revised dependency. A table marked complete or a passing check on the supplied values does not establish coverage. If any deployment decision is missing, ambiguous or conflicting, list **all currently known open items** in Chat by instance and field, explain what answer is needed, and wait. Repeat the whole check after the customer supplies more information. Follow the [completeness review](references/input-confirmation.md#生成前的完整性核对) for deployment-time results and site checks.

Only when that review finds no open deployment decision, present the complete current revision in Chat, including values, sources, defaults and resource bindings. End that turn with: **“这份清单还有需要调整的地方吗？如果全部无误，请单独回复：确认开始生成”**. Wait for the customer's next message. Their reply can approve the displayed list and authorize generation in one step.

Start only when the customer's own reply, after trimming surrounding whitespace, is exactly `确认开始生成` and refers to that displayed revision. A general approval (“确认”, “继续”), an earlier instruction, a quotation, an attachment or the agent's own prompt cannot authorize generation. Until then, answer questions, check values and ask about the remaining decisions. If everything is settled, ask only for the generation reply. Do not run generation or repair commands for this delivery, create a project or scaffold, write or modify `.tf` or `terraform.tfvars`, or paste customer-specific HCL in Chat, even as a preview.

Save the customer's actual reply with the approved input revision in the offline record. After an interruption, resume from that record only for the same authorized revision. For a requested change or repair, return to [Model the request](#model-the-request), repeat the input and completeness checks, then obtain fresh authorization. Reading logs or rechecking an existing, unchanged delivery needs no generation instruction. See the [parameter review and authorization steps](references/input-confirmation.md#何时开始生成).

## Generate and validate

After authorization for this delivery, generate the flat verification model into a fresh project directory:

```text
hcs-tf generate --spec <spec.json> --out <project-r1> --json
hcs-tf validate --project <project-r1> --out <runs> --json
```

Generation exit code 1 identifies an invalid spec. Validation exit code 1 identifies a project or assertion failure. Exit code 2 identifies a usage, workspace, package, or runtime failure. For a workspace error, use the diagnostic to correct the output path or its permissions. A validation pass needs `"status":"passed"`, `"stage":"test"`, and `"passed"` equal to `"expected"`.

Keep the JSON stdout, `generation-report.json`, validation report, and stage outputs.

Use the flat project for the mock test and its evidence. The validator adapts its Terraform and Provider declaration in a temporary copy for bundled Terraform 1.17.1. Build the separate modular deployment project from the confirmed model and preserve the resource set, values, and relationships. Use Terraform 0.12.31 and HCS Provider 2.4.29 unless the customer confirms another target. Report checks for each project separately.

Write human-readable HCL for every deployment delivery, including a single `.tf` file and a repaired project. Apply the [source comment requirements](references/terraform-output-standard.md#可读性与代码注释) in the Terraform files themselves. Explain resource intent, existing-resource reuse, and non-obvious inputs, keys, or dependencies where they appear. Keep comments and interface descriptions in sync when repairing code.

After writing the final deployment files for **each authorized revision**, generate its architecture diagram as part of the same delivery. Reopen the modular project's root and child modules and actual `terraform.tfvars`. Trace the resource instances, connections and effective planned values from those files. Redraw even for a tfvars-only change or a repair. The original request diagram, the flat mock project and a previous revision's diagram cannot establish what the current files implement.

Always deliver a standalone, offline-viewable `ARCHITECTURE.svg` in the deployment root. SVG is the sole output format for every revision, including when a customer mentions another format. Proceed directly without asking the customer to choose. Embed and link that same SVG by relative path in `ARCHITECTURE.md`, replacing any inherited diagram blocks or stale links. Open the SVG and check its revision, resource labels, bindings and displayed values against the final files. In the same handoff, display it or link directly to it and **ask the customer to review the configuration**. Follow [deployment diagram review](references/deployment-diagram.md) for the review steps.

If the review changes a parameter or requirement, return to [Model the request](#model-the-request) for the new revision before editing code, inputs or the diagram. A question about what the existing diagram shows can be answered from the current files.

## Repair within the agreed bound

Before the first repair round, record the customer's confirmed values and relationships in a separate acceptance specification. Include explicit inputs such as the allowed ports and source CIDR, tenant variable bindings, and every intended reference, including relationships that the first candidate is known to omit. State the confirmed outcome in `--intent`. Run:

```text
hcs-tf repair init --expected-spec <confirmed-spec.json> --intent "<confirmed relationship>" --out <repair-session> --json
```

Initialization validates the confirmed specification and stores its specification and generated assertion under `confirmed/`. Later rounds use that stored assertion. Never derive a pass assertion from a candidate specification that may have dropped a customer-confirmed relationship.

For each candidate round, change the source candidate spec and run:

```text
hcs-tf repair run --session <repair-session> --spec <candidate-rN.json> --json
```

The command generates a fresh `round-N/project`, replaces its test with the immutable confirmed assertion, runs the full validation pipeline, and records the result. Inspect `session.json` and, when final, `handoff.json`. Do not edit files under `confirmed/`.

Allow at most three rounds. Stop and hand off when:

- `status` becomes `handoff` with `handoff_reason=repeated_diagnostic_without_meaningful_change`, which occurs on the second round when the diagnostic fingerprint repeats and the candidate has no material semantic change;
- `status` becomes `handoff` with `handoff_reason=round_limit_reached` after the third round;
- the intended relationship is unknown or a runtime failure prevents complete validation.

Flat-project repair is complete only when `status=passed`, the full validation passed, and the test count is expected equals passed. Preserve every round's spec, generation result, validation diagnostics, report path, diagnostic fingerprint, and meaningful-change decision. See [the repair protocol](references/repair-protocol.md) for the file contract and reason codes.

## Deliver

Write the actual `terraform.tfvars` in the deployment project root from the approved input record. Include only the confirmed literal root assignments. Write a comment-only file if the approved set is empty. Keep the separate `confirmed-inputs.json` snapshot in the offline evidence directory. An example file cannot satisfy this handoff.

Run the packaged `hcs-tf inputs check --project <deployment-root> --confirmed <offline-evidence/confirmed-inputs.json> --json`. Require exit 0 and `status=passed` before handoff. Trace each approved instance key from the root input through module arguments to its actual consumer; record the result alongside the check. An equal value file cannot establish that a module uses the intended variable. Repeat both checks on the repaired delivery.

When the customer approves using an omitted root variable's declared default, record the approved value in a separate offline `confirmed-defaults.json` and add `--confirmed-defaults <offline-evidence/confirmed-defaults.json>`. Confirm drift with the customer before changing that record. [Recording defaults](references/input-confirmation.md#记录采用的默认值)

Inspect all network `issues` and `pending` entries. Recheck the effective values at the resource for custom names, derived gateways, defaults and secondary ranges using the same network review. Record what was verified, the affected instance and any outstanding site check in the handoff and operator instructions.

Deliver the modular project and root files specified by the [Terraform output standard](references/terraform-output-standard.md). Keep the flat mock project and its evidence separate from the deployment directory.

Before handoff, review each delivered `.tf` file for useful comments and verify that variable and output descriptions match the code. Fix missing or stale explanations before marking the delivery complete.

Include `DEPLOYMENT-MAP.md` and a self-contained `OPERATIONS.md` for the human operator. The latter uses only native Terraform and the operating system shell and tells the operator what reviewed files to return through Chat.

Return a compact handoff containing:

- status, modular deployment project path, and flat verification project path
- exact `hcs-tf`, Terraform, Provider, host OS, and architecture
- commands and exit codes
- confirmed intent, confirmed specification and assertion SHA256 values
- each repair diagnosis, semantic fingerprint, meaningful-change result, and spec change
- validation report path, expected/passing test counts, and remaining diagnostics
- deployment-project formatting, initialization, and static validation results or pending checks
- delivery ID, resource-address map, operator instructions, path to this revision's verified diagram, and customer review status (pending until the customer responds)
- path to the real `terraform.tfvars`, approval revision, input check result and binding review
- supplied, derived, and unresolved inputs or relationships
- mock-plan scope and the assets requiring review before real deployment

State that tenant permissions, quotas, image and flavor availability, availability-zone capacity, network policy, and Terraform apply behavior remain outside a passing mock plan.
