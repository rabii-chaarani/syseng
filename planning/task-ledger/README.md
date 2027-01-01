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

Successful commands return JSON. A failed command exits nonzero and reports the reason on stderr. The [model approval status](../../docs/model-history.md#model-approval-status) and [project rules](../../AGENTS.md#implementation-task-ledger) govern task eligibility and verification.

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

## Reconcile the shared plan

Run from the checkout that owns the database. Build both tools as described above. Keep a consistent SQLite backup outside the working tree. Use the same checkout for the rehearsal and live run, and pass a different database path with `--db` for the rehearsal.

```sh
sqlite3 -readonly planning/task-ledger/syseng-tasks.sqlite3 '.backup /private/tmp/syseng-before-reconciliation.db'
python3 planning/task-ledger/ledger.py audit --root .
python3 planning/task-ledger/ledger.py reconcile --root . --expect REVISION_FROM_AUDIT
python3 planning/task-ledger/install_hooks.py
python3 planning/task-ledger/ledger.py session
```

If the working model already differs from the approved model, supply `--approved-root PATH` on both preview and application, using a clean checkout matching the approved digest. The ledger saves the approved inventory. A different model must match the fetched main or dev tip and its generated inventory. Reuse the same preview and transaction to adopt that approved revision. The original ledger metadata remains the historical record. An unscoped model difference suspends product work until it can be resolved. Run `show` on the named guard to see the required correction.

The audit runs the proposed reconciliation inside a transaction and rolls it back. Inspect `added`, `resolutions`, `suspended`, the edge changes and `outside_before` and `outside_after`. These show original tasks outside the integrated evidence chain before and after reconciliation. It includes support tooling. The plan connects a prerequisite to the first consumer that needs it. The original global plan and model hashes identify the original schedule. The audit also reports the observed model, manifest and input tree hashes.

Reconciliation checks the preview revision under the writer lock and compares inputs again before commit. A mismatched revision requires a fresh preview. The migration installs a compatibility fence on protected tables. Update cached ledger binaries before activation. Other clients must use the current binary with the shared database. An old writer fails with a missing `syseng_plan_v1` function. To recover a failed deployment, stop dispatch, back up the current state, and verify the pre-migration snapshot and any intervening claims before restoring it.

The hook installer adds the audit to local Codex session start and stop alongside existing hooks. Other clients run `session` before dispatch. Ledger commands refresh affected obligations before acting. Plans and amendments that introduce cycles roll back. A failed audit cannot authorise work. Read `show TASK` for the owner's current waiting list, then inspect each prerequisite to find the required proof. A suspended owner uses `resume TASK --agent ID` to check eligibility after the finding clears. Release relinquishes ownership and preserves outstanding obligations. A superseded record remains available for historical inspection.

### Evidence and delivery

For a reconciled ledger, use the [receipt schema](../internal/gates/README.md). The Red and Green use the implementation task ID as their common scope. Pin the actual model SHA recorded for that task or its scoped amendment. For a linked Git checkout use its commit ID and the SHA-256 of the bytes returned by `git ls-tree -rz --full-tree COMMIT`. For a local uncommitted snapshot matching the approved model, use the session's `tree_sha256` in both source fields. Keep proof artifacts at stable absolute paths. A historical Red with plain-text evidence requires a structured replay supplied as `--red-evidence` during Green completion. The replay run artifact must contain the original Red evidence bytes. Native receipt and full verification tasks keep the native qualification schema above.

Resolution receipts must identify the exact resolution task as their target. Their evidence file is a JSON observation containing `target` (resolution ID), `criterion` (SHA-256 of the exact UTF-8 outcome without a newline), `model` (model digest), `source` (source revision), `boundary` (the method), `observed` (the actual result) and `result` (`pass`). Positive draft admission also requires true `admitted`, `writer_ready` and `scenario_absent`. UC04 requires a `cases` map with passing results for both port cases. Provider verification requires the `production-provider` boundary and true `correlated`. Collect targeted evidence for the stated condition. A component check requires the `component-port` boundary. A successful stage check authorises only that exact task, revision pair and stage.

```sh
python3 planning/task-ledger/ledger.py delivery draft --task TASK --head HEAD_SHA --base BASE_SHA --evidence "$RECEIPT"
python3 planning/task-ledger/ledger.py delivery merge --task TASK --head HEAD_SHA --base BASE_SHA --evidence "$RECEIPT"
python3 planning/task-ledger/ledger.py delivery release --task TASK --head HEAD_SHA --base BASE_SHA --evidence "$RECEIPT"
```

Invoke the appropriate delivery command from the trusted coordinator before opening or updating a draft, merging or releasing. Recheck after any change to the commit pair. A nonzero result stops that action. For delivery, hash the bytes from `git ls-tree -rz --full-tree HEAD_SHA` as the source tree. For draft evidence, hash the exact output of `git diff --no-ext-diff --binary --no-renames BASE_SHA HEAD_SHA --`. A delivery check runs locally against the shared ledger. Remote enforcement requires a trusted runner with access to the ledger and evidence.

## SysML acceptance for implementation tasks

The PlanGenerator owner controls the default-off `SYSENG_ACCEPTANCE=1` rollout. Remove the flag after all clients have been upgraded and the engineer approves permanent enforcement. The generator and ledger share a catalog compiled from the approved model. From a matching checkout, run `go generate ./planning/internal/acceptance` and check that the catalog is unchanged. A new approval requires reviewing the inventory digest, source bindings and generated diff together.

Use the flag for both the plan generator and the ledger preview. The generator includes the behaviour, conditions, expected results, model sources, acceptance ID and receipt artifact on each Red and Green. A gap means the work cannot be assigned. The ledger derives its own decision from recorded model references and approved inputs. The first catalog covers verified requirements, workflow and lifecycle context, and typed port and connection exchanges. A different revision or unsupported task scope stays on hold until its approved sources can be resolved.

On a consistent SQLite backup, use the audit and reconciliation commands above with the flag set. Compare `acceptance_holds` and `historical_findings`. Only unfinished work can be held. A historical finding creates no dependency. Check the installed clients, concurrent claims, existing evidence and recovery before live adoption. Reconciliation with the flag installs a persistent writer and queue compatibility check. Clearing the environment variable after that does not disable enforcement. An audit alone makes no persistent change. Follow the recovery steps above if activation fails.

Use `show TASK` to inspect `acceptance`. For a valid task, save the decoded `acceptance.artifact` string as UTF-8 without a trailing newline. Use `acceptance.id` for both the receipt's acceptance ID and the SHA-256 of this file. Keep the same file and test for Green. The original Red receipt and replay rules still apply. Release remains available for held claims.

For an unfinished Green with a structured Red recorded before activation, keep every original receipt field required by the pair validator. If the same test proves equivalent criteria, include a passing required check named `approved-criteria:<acceptance.id>` with the generated artifact. The independent review evidence must be JSON with `acceptance_id`, `red_sha256` (digest of the exact stored Red receipt bytes), and `equivalent` set to true. Record the coverage rationale with that review. When the test does not prove the same criteria, use a reviewed task amendment and fresh paired evidence. Do not overwrite the historical Red.

### Scoped native macOS acceptance

The historical task names `DesktopDeployment.UC01.VM.P5` through `P9` refer to native macOS work. The [reviewed crosswalk](../internal/acceptance/native.json) binds these pairs to model `7a1e0454…` at source `3b4caf34`. The catalog verifies its digest at load. Before changing it, verify each file digest and qualified element against that revision, both R2 approvals and the NativeMac.R1 disposition. Review the new scope before updating the digest. Never change the shared baseline to resolve a scoped task.

P5, P6 and P7 cover writer settlement, confined workers and authenticated exchanges. MODEL criteria describe the approved obligations. QUALIFICATION criteria add checks for the deployment environment. A ready task grants no administrative permission. P8 and P9 remain held until approved sources cover checkpoint export and independent recovery of a fresh installation. Their gap IDs appear in the audit and task detail. Existing ownership, dependency and receipt checks apply to every phase.
