# Syseng task ledger

From the checkout that owns the ledger, use the pinned Go toolchain and the checked-in module dependencies.

```sh
go run ./planning/task-ledger status
go run ./planning/task-ledger ready
go run ./planning/task-ledger show LocalBroker.port.engineerWorkflows.implement.red
```

For repeat use or for a shell without Go on `PATH`, build the two local executables first. The original Python commands launch these executables when present.

```sh
mkdir -p planning/task-ledger/.bin
go build -mod=readonly -o planning/task-ledger/.bin/ledger ./planning/task-ledger
go build -mod=readonly -o planning/task-ledger/.bin/tdd-plan ./planning/tdd-plan
```

On Windows, append `.exe` to both output names.

From a linked worktree, pass `--db` before the command with the absolute path to the shared `syseng-tasks.sqlite3`. Locate its checkout with `git worktree list --porcelain`. Keep the SQLite file and verification evidence in their local storage.

## Dispatch

- Use `ready` to find tasks whose direct prerequisites are complete. Eligible Greens appear first. `list` reports `execution_order` derived from current dependencies, even under a state filter. The stored `batch`, `batch_position`, and `serial_order` fields identify the original schedule for evidence lookup.
- Use `show` to identify the paired task, model and plan pins, and prerequisite outcomes. Before assigning a task, record its approved source and model revisions, confirm that the checkout includes the prerequisite changes, and name the remaining acceptance criterion. For a split endpoint, consult the parent Red and Green before defining what the child test must demonstrate.
- Complete the Red after the test fails for the expected reason, then claim the Green and run the same test. Use a unique agent ID and record the actual revision and observed result.

```sh
go run ./planning/task-ledger claim TASK --agent agent-a
go run ./planning/task-ledger complete TASK --agent agent-a --evidence 'revision and observed result'
go run ./planning/task-ledger block TASK --agent agent-a --reason 'specific blocker and evidence reference'
go run ./planning/task-ledger release TASK --agent agent-a
```

Successful commands return JSON. A failed command exits nonzero and reports the reason on stderr. The [model approval status](../../README.md#model-approval-status) and [project rules](../../AGENTS.md#implementation-task-ledger) govern task eligibility and verification.

## Plan generation and qualification

```sh
go run ./planning/tdd-plan architecture.json scaffold.json tdd-plan.json
```

The plan inputs and OpenSysML model must share a revision. Use `--component-subtasks` to opt into endpoint-specific Red/Green pairs. The aggregate Green checks the original Red and all endpoint Greens. The CLI writes a new JSON file exclusively.

Use `--task-subtasks` to include ordered subtasks for every scheduled Red, Green, and verification task in the plan's `subtasks` object. The generator uses each task's approved outcome and owned verification cases. Native worker groups include the assigned write scope and process-tree cleanup. Execute the subtasks under the parent claim and record evidence through the existing parent completion command.

```sh
go run ./planning/tdd-plan --task-subtasks architecture.json scaffold.json tdd-plan.json
go run ./planning/task-ledger add-task-subtasks
go run ./planning/task-ledger show WindowsX64.worker
```

The coordinator command adds subtasks to the current ledger snapshot. `show` displays the group under its parent. The installer preserves existing task records, claims, evidence, and dispatch order. It validates the amendment digest before append or retry. Run the command again after adding parent tasks to generate their groups.

Each full native verifier depends on its platform’s UC02 save-receipt check. For the live ledger, the coordinator installs the reviewed amendment with `go run ./planning/task-ledger add-native-receipt-checks`. The command requires both full verifiers to be pending and unowned on first application, and records the amendment digest in `status`. An exact repeat verifies the installed definitions and edges.

The receipt check freezes the native build and effective profile inventory and records the three interruption windows for the authorized profiles. Apply the [Stage 8 acceptance criteria](../../docs/stage-8-qualification.md#uc02-planning-recovery) and obtain independent review. Full verification uses the exact reviewed build and profile inventory from the receipt check. Keep a scoped run’s report in durable evidence storage and record its pending cases until the required verdicts are settled.

For both receipt and full native verification, pass a JSON object to `complete --evidence` with these fields.

| Field | Required value |
| --- | --- |
| `verdict` | `pass` |
| `model_revision` | The ledger’s approved SHA-256 model revision |
| `native_build_sha256` | SHA-256 of the exact frozen native build |
| `profile_inventory_sha256` | SHA-256 of the approved effective profile inventory used for the run |
| `report_ref` | Durable reference to the qualification report |
| `review_ref` | Durable reference to the review of that report |

Use lowercase hexadecimal digests. Full verification uses the receipt record’s model, build, and inventory digests. Its report and review must cover the full verification scope. A combined report can cover both steps when its reviewed evidence specifies both scopes.
