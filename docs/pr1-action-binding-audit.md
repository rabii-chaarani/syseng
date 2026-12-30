# PR #1 Go action binding disposition

The engineer approved the binding format and the traceability exception on 4 December 2026 (Australia/Darwin) for PR #1 targeting `dev`. The approved model snapshot SHA-256 is `9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b`. The baseline source checkout is `020292069b7ae2d5266996712d6e9d203c2255ec`. [PR #1](https://github.com/rabii-chaarani/syseng/pull/1)

The audit inventories 389 authored named actions, including 69 owned by verification packages and 320 relevant to production. It verifies 320 binding rows for 316 distinct production actions. Those rows contain 314 interpreted sites and six provider dispatches.

Four production actions remain unbound. They are `RunEarlySimulation` and its `clearPrevious`, `executeRequestedSimulation`, and `reportScenario` usages. The six provider dispatches still need evidence of the production callbacks and their wiring. [Approved dispositions](pr1-action-binding-dispositions.json)

## Run the audit

Set `SYSML` and `GO` to the pinned OpenSysML 0.13.0 and Go 1.27.4 executables. Run the default audit from the repository root to enforce full implementation traceability. The compiled command returns 0 on success, 1 for findings and 2 for execution errors. Pass `--current-bindings` alone to emit the current binding diagnostic as JSON.

```sh
audit_dir=$(mktemp -d)
GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local go build -mod=readonly -o "$audit_dir/traceability" ./tests/model/traceability
"$audit_dir/traceability" \
  --sysml "$SYSML" \
  --go "$GO"
```

Use `--pr1-baseline` for PR #1. This mode also verifies the exact production Go source set. It requires the approved model digest, the exact bindings and dispositions, verification package ownership for all 69 verification actions, and passing need, use-case, requirement and verification links.

```sh
audit_dir=$(mktemp -d)
GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local go build -mod=readonly -o "$audit_dir/traceability" ./tests/model/traceability
"$audit_dir/traceability" \
  --sysml "$SYSML" \
  --go "$GO" \
  --pr1-baseline
```

Both audit modes require the reviewed runtime and Go module fingerprint. Re-establish the dispatch evidence before recording a new fingerprint for modified runtime sources. The default audit exits 1 while the product gaps below remain open. Closing them requires verified production functions, callback wiring and the corresponding product verification evidence.

## Product closure

| Approved owner | Open work | Required product verification |
| --- | --- | --- |
| Design Control | Implement `RunEarlySimulation` and its three nested usages in the production route. | Verify R-UC01-09 / VC-UC01-09. An engineer's early request starts the selected simulation, an agent request does not, and scheduled final-validation execution remains correct. |
| Model Review and Execution | Wire concrete callbacks for `CheckExercisePrerequisite`, `ResolveScenario`, `CheckScenarioStart`, and `ExecuteScenario` at the five UC08 sites listed in the JSON disposition. | Run product cases VC-UC08-01/02/03 for successful execution, each start blocker, post-start missing behavior, interruption, and the exact ordered observations from that invocation. |
| Planning with Project Records | Wire concrete persistence at the existing `saveCandidate` site, owned by Project Records. Keep Planning responsible for the caller and retry behavior. | Verify R-UC02-10 / VC-UC02-10, failed-save retry VC-UC02-14, and VC-UC02-11. Durable save precedes response, the reply matches the saved plan and request ID, failure keeps the request open, retry uses the same request, and the successful request closes. |

Record the reviewed commit and passing scoped audit in PR #1.
