# Delivery evidence gates

`gates.Validate(phase, evidence, redEvidence string) error` validates JSON receipt contents. `evidence` is the current receipt. `redEvidence` must contain the original Red receipt for `green`; it must be empty for every other phase. Validation is read-only.

Receipts use schema version `1`. Unknown fields and multiple JSON values are rejected. Every receipt has this common envelope:

```json
{
  "schema_version": 1,
  "phase": "red",
  "scope": {"kind": "task", "id": "ArtifactGeneration.UC05"},
  "source": {"revision": "<40 or 64 lowercase hex>", "tree_sha256": "<64 lowercase hex>"},
  "model": {"revision": "<40 or 64 lowercase hex>", "sha256": "<64 lowercase hex>", "approved": true},
  "red": {}
}
```

The phase must agree with the `phase` argument and exactly one of `red`, `green`, `verification`, `resolution`, `draft`, `merge`, or `release` must be present. Red, Green, and verification receipts use `scope.kind: "task"`; draft, merge, and release use `"stage"`; resolution accepts either. Scope IDs are the ledger task or approved stage IDs. Model pins must be approved and identical across paired Red and Green receipts. Source revisions may differ between Red and Green.

This package checks receipt structure, phase rules, pin formats, and referenced file digests. The caller must bind the receipt's scope, approved model, and required-check list to the authoritative task ledger and approval record; the `approved` and `required_checks` values alone are not an approval authority.

Each evidence artifact has exactly this shape:

```json
{"path": "evidence/test.log", "sha256": "<64 lowercase hex>"}
```

Paths are opened relative to the process working directory unless absolute. Each path must resolve to a regular local file whose bytes match the recorded SHA-256. The gate never writes to receipt or artifact files. Keep historical receipts and their referenced artifacts at immutable paths; changed or missing bytes make validation fail.

## Phase proof fields

The phase key contains only the fields listed for that phase. `artifact` means the local-file shape above.

| Phase | Required proof fields and acceptance rules |
|---|---|
| `red` | `acceptance_id`, `acceptance` artifact, `test_id`, `test_command`, `test_source` artifact, `result: "fail"`, `failure_class: "expected"`, `failure_reason`, `run` artifact. This records the expected pre-implementation failure. |
| `green` | Same `acceptance_id`, `acceptance`, `test_id`, `test_command`, and `test_source` values as Red; `result: "pass"`; `run` artifact; non-empty `required_checks` array; independent passing `review`. Each required check is `{ "name": string, "result": "pass", "evidence": artifact }`. Review is `{ "reviewer": string, "independent": true, "result": "pass", "evidence": artifact }`. Green validates the supplied Red receipt and rejects any mismatch in task scope, model pin, acceptance identity/artifact, or test identity/source. |
| `verification` | `case_id`, `boundary`, `result: "pass"`, `expected`, `observed`, and `evidence` artifact. The boundary names the required execution boundary for that verification case. |
| `resolution` | `target`, `method`, `result: "pass"`, `claim`, and `evidence` artifact. The target identifies the external finding or blocker whose resolution is being claimed. |
| `draft` | `approved_base` revision; non-empty, unique, clean repository-relative `changed_paths`; `diff` artifact; non-empty `evidence` artifact array; `findings_disclosed: true`; and a `findings` array. Use an explicit empty array when the review found no findings. |
| `merge` | Passing `traceability`, `integration`, and `qualification` checks, plus independent passing `review`. Every check is `{ "name": string, "result": "pass", "evidence": artifact }`; review has the same shape as Green review. |
| `release` | Passing `production` and `platform` checks. Each check is `{ "name": string, "result": "pass", "evidence": artifact }`. |

Green compares the exact approved acceptance artifact and test source used for Red, including their paths and hashes, along with the test ID and command. A new source revision is expected for Green and is not required to equal Red. The approved plan/reviewer remains responsible for listing all required checks in Green; this package validates that every declared check passed and has intact local evidence.

Example Red proof:

```json
{
  "acceptance_id": "VC-UC05-01",
  "acceptance": {"path": "model/verification/VC-UC05-01.sysml", "sha256": "<64 lowercase hex>"},
  "test_id": "TestApprovedAcceptance",
  "test_command": "go test ./src/broker -run TestApprovedAcceptance",
  "test_source": {"path": "tests/Syseng/broker/acceptance_test.go", "sha256": "<64 lowercase hex>"},
  "result": "fail",
  "failure_class": "expected",
  "failure_reason": "the approved behavior is absent",
  "run": {"path": "evidence/red.log", "sha256": "<64 lowercase hex>"}
}
```
