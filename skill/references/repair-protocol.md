# Repair protocol

The repair flow protects customer-confirmed relationships from being weakened by a candidate specification.

## Establish the confirmed expectation

Create `confirmed-spec.json` from the customer's confirmed requirement, independently of the first candidate to repair. Keep the intent short and explicit.

```text
hcs-tf repair init --expected-spec confirmed-spec.json --intent "app.security_group_ids must contain web.id and the tenant operations security group" --out repair-session --json
```

Successful initialization:

- generates and validates `confirmed/project`;
- stores `confirmed/spec.json`;
- stores the independently generated `confirmed/mock.tftest.hcl`;
- records SHA256 values for the confirmed spec and assertion;
- writes `session.json` with `status=ready`.

Invalid confirmed inputs or failed mock assertions produce exit 1 and `handoff_reason=confirmed_expectation_failed`. Use a new output directory to initialize with a corrected confirmation. A filesystem failure during generation produces exit 2 at the workspace stage. When the session can be saved it records `handoff_reason=runtime_failure`.

## Run a candidate round

Create one candidate spec for each round. Run at most three rounds.

```text
hcs-tf repair run --session repair-session --spec candidate-r1.json --json
```

Each run:

1. verifies that the confirmed spec and assertion have not changed;
2. creates a new `round-N/` attempt directory;
3. stores the exact candidate spec;
4. generates a fresh project inside the attempt directory;
5. checks that the candidate contains the confirmed resource addresses and identifies any additions or omissions at the `spec` stage;
6. copies `confirmed/mock.tftest.hcl` over the generated test and runs the complete validation pipeline for an accepted resource set;
7. records the validation report, diagnostics, diagnostic fingerprint, semantic fingerprint, and meaningful-change result;
8. writes `session.json`, plus `handoff.json` when the session becomes final.

If a candidate cannot decode or generate, the round still records its spec, failure stage, and report. Submit a corrected candidate to the same session while `status=needs_repair`. When a package upgrade changes the generated confirmation, initialize a new session from the stored confirmed spec to adopt the new assertions.

If the customer confirms a resource addition, removal or address change, initialize a new session from that updated confirmation. Keep the original session as evidence.

## Decisions

If a run stops before saving `session.json`, correct the reported workspace problem and repeat `repair run`. Once the original process has exited, the next attempt uses the same round number in a fresh directory and preserves earlier files. Use the `project`, `spec` and report paths in the command result and session record. If the session is locked, wait for the running command to finish.

If writing `handoff.json` fails after the terminal session was saved, correct the output-directory problem and repeat the same command with the original input. The CLI restores the recorded handoff, exit code and round evidence without consuming another round. A failed confirmation can be recovered by repeating its original `repair init` command.

| `status` | `handoff_reason` | Meaning |
| --- | --- | --- |
| `needs_repair` | omitted | A substantive change was attempted and another round is allowed. |
| `passed` | omitted | The confirmed assertion and full validation passed. |
| `handoff` | `repeated_diagnostic_without_meaningful_change` | The second round repeated the previous diagnostic fingerprint and repair-relevant specification content did not change. |
| `handoff` | `round_limit_reached` | The third completed round still failed. |
| `handoff` | `runtime_failure` | Terraform or Provider execution failed and cannot be repaired as a Terraform project defect. |
| `handoff` | `confirmed_expectation_failed` | The independently confirmed specification did not pass. |

The semantic fingerprint ignores top-level display names, resource ordering, and descriptions. It includes resource identity and types, arguments, blocks, variables, and `$ref`/`$var` relationships. String sets use the Provider Schema to normalize member order and duplicates. Lists retain order and repeated values.

The diagnostic fingerprint uses diagnostic severity, summary, detail, and resource address. When a stage provides no structured diagnostic, it uses the stage and its failure detail. Source locations are excluded so line movement in a regenerated test does not look like a different defect.

## Required handoff evidence

`handoff.json` contains the confirmed intent and asset paths, expected-validation result, every completed round, semantic and diagnostic fingerprints, meaningful-change decisions, generation reports, validation summaries, and the final status and reason. Treat it as the machine-readable repair record and retain the referenced directories and reports.
