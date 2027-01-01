# syseng

At the start of each session in this repository, read and follow the [`$sysml-v2-software-modeling` skill](docs/skills/sysml-v2-software-modeling/SKILL.md). Apply the project’s stage sequence and approval gates below.

The SysML v2 model entry point is `model/system_model.sysml`. Stakeholders and their needs are in `model/needs/`. Implementation belongs in `src/` and executable tests in `tests/`.

## Codex Cloud

- In a hosted Cloud task, run `bash scripts/setup-codex-cloud.sh --refresh` from the repository root before the first source lookup and after the checkout or indexed source changes when no graph watcher is active. Stop if the refresh fails. Use the codebaseGraph CLI if its MCP server is unavailable. Use OpenSysML for SysML model queries. In a shell that skips Bash startup files, load the tools with `. "$HOME/.local/share/syseng-cloud/env.sh"`.
- In hosted tasks, read `~/.local/share/syseng-cloud/toolchain-v1/marketplace/ponytail/skills/ponytail/SKILL.md` and apply Ponytail in full mode. Run `ast-metrics lint` from the repository root before handoff and report its exit status. The CLI path and hook trust steps are in the [Cloud setup guide](docs/codex-cloud.md).

## Agentic proposal review and approval

Use this workflow for consequential engineering proposals. The calling agent owns the draft, revisions, and implementation. Run both subagents with `model: "gpt-6.2-sol"`, `reasoning_effort: "max"`, and `fork_turns: "none"`. Give each agent the exact draft revision, the decision requested, the approved scope, and the relevant evidence.

1. **Review.** Spawn an independent, read-only reviewer and direct it to follow the [`$adversarial-proposal-review-engineer` skill](docs/skills/adversarial-proposal-review-engineer/SKILL.md). Ask for a recommendation, evidence-backed findings, and the conditions for proceeding. Resolve blocking findings and re-review the affected parts of the revised draft.
2. **Decide.** Give the reviewed draft, findings, and responses to the `engineering-decisions` subagent. Direct it to follow the [`$engineering-decisions` skill](docs/skills/engineering-decisions/SKILL.md). Wait for its decision on technical readiness and any remaining choices within approved scope. Record the reviewed revision, rationale, and required verification before proceeding.
3. **Respect approval boundaries.** Technical clearance applies only to work already authorised. the approval of `engineering-decisions' for MBSE stage advancement, scope changes, reversals of prior approvals, new permissions, is valid. Human Engineer only approves Needs, Use Cases, requirements and Architecture

## MBSE stage approval

- Interview the engineer about stakeholder needs and draft each stage from their answers. Use the engineer-approved sequence below. Any change to the sequence requires explicit engineer approval.
- For each capability, work on the earliest unapproved stage and keep edits within that stage. Present its draft for explicit engineer approval before advancing. A numbered choice counts as stage approval only when the selected option explicitly approves the draft.
- Establish the use case’s actors, goal, trigger, main and alternate flows, and observable outcome. Obtain use-case approval before drafting or editing its requirements, verification plans or cases, behaviour, architecture, interfaces, analysis cases, or implementation. Review any existing downstream drafts after that approval.

1. Stakeholder needs
2. Use cases
3. Requirements
4. Verification cases
5. Behaviour
   1. Workflow order-once approved move to 2. 
   2. Model workflow state machine
6. Architecture
7. Interfaces
8. Tech Stack proposal for Architecture
9. Focused analysis case
10. Completed verification cases
11. Final validation

Check the [model approval status](docs/model-history.md#model-approval-status) for capabilities awaiting review. Keep approval records, revision hashes and review outcomes in that history file. Keep the root README focused on usage and development.

## Implementation tracking

The approved SysML model governs architecture, interfaces, behaviour and lifecycle. It defines scope, dependencies and acceptance criteria. Use the implementation plan to sequence work, Linear to track ownership and progress, and Git, test results and CI to document verification.

- Before starting or resuming a slice, check its Linear issue against the approved model revision and plan. Link prerequisites using Linear’s blocking relationships. Confirm each prerequisite is complete and its changes are present in the checkout.
- Assign one owner, record the working branch and agent ID, and move the issue to In Progress. Recheck ownership before editing. Stop on conflicting assignments, unresolved blockers or unexplained model drift. Record the blocker and what would resolve it in Linear.
- Track Red and Green on the same issue. Record the failing test and baseline before implementation, then link the passing commit, test results, CI run and PR as they become available. Keep the issue open until its acceptance and review criteria are met.
- Before opening or updating a PR, merging or releasing, reconcile the issue, prerequisites and verification evidence with the approved model and current Git revisions. Repeat when the candidate or base changes. Rerun affected checks and review before relying on earlier results.

## Multi-agent workflow

- **Coordinate.** One coordinator owns dispatch, questions to the engineer and integration. Work directly on small or tightly coupled changes. Delegate a self-contained slice to one owner. Start with one worker and expand to at most three when approved slices are ready and have disjoint writable paths.
- **Assign.** Check MBSE stage eligibility and Linear issue readiness. Give each worker the stage or Linear issue, exact baseline, deliverable and writable paths. Confirm prerequisites are present in the worker’s checkout. Assign one writer per file and sequence overlapping work. [MBSE stage approval](#mbse-stage-approval) · [Implementation tracking](#implementation-tracking)
- **Reassign and integrate.** Stop the outgoing worker’s edits and preserve their changes and evidence. Record the handoff and update the Linear assignee before the next worker starts. The coordinator serialises authorised integration and Git delivery.
- **Staff reviews.** Use a fresh, read-only reviewer for PC-13. Apply the required profile of the selected review method in place of the final-review default when it specifies one.

Follow the existing delivery rules for Red/Green, verification, review criteria, evidence, handoff and PRs. [Production delivery and coherence](#production-delivery-and-coherence) · [Git delivery](#git-delivery)

### Assignment settings

Apply each profile when the coordinator assigns the role. Proposal review and engineering decisions follow the existing review and decision sequence. [Agentic proposal review and approval](#agentic-proposal-review-and-approval)

| Assignment | `agent_type` | Model | Effort | `fork_turns` |
|---|---|---|---|---|
| Coordinator | Current agent | Inherit | Inherit | — |
| SysML modelling | `worker` | `gpt-6.2-sol` | `high` | `none` |
| Red/Green implementation | `worker` | `gpt-6-luna` | `max` | `none` |
| Independent verification | `default` | `gpt-6.2-sol` | `high` | `none` |
| PC-13 final review | `default` | `gpt-6.2-sol` | `max` | `none` |
| Proposal review | `default` | `gpt-6.2-sol` | `max` | `none` |
| Engineering decision | `engineering-decisions` | `gpt-6.2-sol` | `max` | `none` |

## Model organisation

Keep authoritative SysML v2 sources under `model/`. Organise files by modeling role first and capability second. Each definition has one owning package. Other packages reference that definition through imports.

### Directory responsibilities

| Path | Responsibility |
|---|---|
| `model/system_model.sysml` | Defines the `SysengModel` entry package, its public re-exports, and system-level `satisfy` assertions. Bind each satisfying feature to the corresponding requirement subject. |
| `model/needs/` | Identifies stakeholders and records the outcomes they need from the system. |
| `model/use_cases/` | Describes interactions at the system boundary, including actors, subject, goals, triggers, main and alternate flows, and observable outcomes. |
| `model/requirements/` | Defines verifiable obligations and traces them to their sources. Group capability requirements by use case and cross-cutting requirements at system level. Use typed assumed and required constraints for decision-critical conditions the toolchain can evaluate. |
| `model/architecture/` | Defines system composition, component connections, and shared port and interface contracts. Use typed ports to identify what crosses a boundary and in which direction. |
| `model/architecture/subsystems/` | Defines subsystem structure and exposed ports. Identifies which parts exhibit behaviour and hold state. |
| `model/behaviour/` | Owns behavioural definitions and organises them by how the behaviour is expressed. |
| `model/behaviour/workflows/` | Defines action sequences, decisions, parallel paths, and alternate flows. Use messages where interaction order matters. When a use case has more than one file, group use case workflow in its own folder and simulations should be in their own folder|
| `model/behaviour/state_machines/` | Defines state-dependent behaviour. Identify the entity whose lifecycle is modeled, how its initial state is selected, and each transition’s source, target, and applicable trigger, guard, or effect. When a use case has more than one file, group use case state-machine in its own folder|
| `model/analysis/` | Holds analysis cases and trade studies that support design decisions. Record the alternatives, assumptions, measurable criteria, and evidence. Route findings that affect requirements or verification plans through the applicable approval stage. |
| `model/library/` | Defines reusable types and modeling metadata. Keep capability-specific definitions with their owning artifact until they have a shared use. |
| `model/verification/` | Defines verification cases and their modeled execution support. Draft cases against approved requirements and identify the subject, conditions, method, expected outcome, pass criteria, and `verify` links. At the Completed verification cases stage, add detailed procedures and execution support, run applicable checks, and record the evidence. |

Create a directory when its first model artifact needs a home. `model/behaviour/state_machines/` and `model/analysis/` are proposed locations for future artifacts.

### Behaviour and verification

Within the behaviour stage, first model **what work runs and in what order**, then model the workflow state machine to describe **when that work can start, continue, or stop**. Reference workflow actions from state entry, do, or exit behaviour, or from transition effects, according to when the work runs.

Model observable rejection, timeout, failure, and recovery paths. Where events can compete, specify how the system resolves them or which outcomes are permitted. Review state machines for unreachable states, unintended dead ends, overlapping guards, and competing events. Link requirement-relevant transitions and rejected events to verification cases that check both the observable response and the resulting state.

A `satisfy` assertion records a design claim. A verification case defines how to evaluate it. Execution evidence records the observed verdict against a model revision and, where applicable, a software build. Keep executable test drivers, fixtures, repository validation rules, and test queries in `tests/model/`. Keep implementation in `src/`.

### Model and code complexity

- Use the Model Complexity Index (MCI) while editing or implementing behaviour. Both `python3 tests/model/check_workflow_complexity.py` and whole-model validation require an MCI strictly below 50 for each SysML file under `model/`.
- Run `node tests/model/report_sysml_mci.cjs PATH_TO_MODEL_FILE` for a file's score and definition hotspots. The report accepts an extension directory as its second argument. Runtime path feasibility and test coverage require separate evidence.
- Give each action one responsibility and keep its success and failure outcomes explicit. Remove repeated checks only when the original check establishes the condition for the same data, state, and revision at the point of use. Use named outcomes to route subsequent work, and centralise repeated decisions where their inputs and failure semantics agree.
- Extract an action or code function when it has a clear contract and can be verified in isolation. Review the file's MCI and definition hotspots after a split. Preserve the visibility and priority of failure outcomes, and keep guards readable.
- In implementation code, keep orchestration, policy decisions, and side effects at their respective ownership boundaries. Use early returns where they make failures clearer, reuse existing validators, and use a data table for uniform rules when rule order and reported outcomes remain explicit.
- Preserve approval, rejection, timeout, recovery, and other required paths. Check the affected branch traces, observable outcomes, and resulting state before and after a refactor. Follow the existing MBSE approval stages for any model changes.

### Naming, ownership, and changes

- Name use-case files `UCnn.sysml` and related capability files `UCnn_<purpose>.sysml`. Use descriptive names for shared files. Follow the `Syseng` package naming convention and include the use-case ID in capability-specific package names.
- Import definitions from their owning packages. Use private imports for internal dependencies and public imports for intentional re-exports.
- Preserve IDs and qualified names when moving files. When a rename is necessary, update references, trace links, queries, and fixtures together.
- Keep edits within the earliest unapproved stage for the affected capability. Present that stage for explicit engineer approval before advancing. Run the whole-model validation and traceability checklist after structural changes.

## Validation and traceability

After every change to the SysML model or its validation rules, run the checks below from the repository root against the entire model. Rerun all checks after any fix so the reported results reflect the final model.

1. Run whole-model validation. Require exit `0`, zero warnings, zero self-check violations, zero unevaluated checks, and zero invalid, duplicate, or unused imports. This runs the 50 bundled OpenSysML self-check rules and the repository’s `SysengRules`.

   ```sh
   python3 tests/model/check_model.py
   ```

2. Run the [document queries](README.md#document-queries) with all model files loaded. Require exit `0`. Confirm that each requirement covered by the queries has a positive `satisfy` assertion and a verification link.

3. Run the whole-model traceability audit. Require exit `0`. Review any missing links among needs, use cases, requirements, design satisfiers, and verification cases, along with any unassessed implementation links.

   ```sh
   audit_dir=$(mktemp -d)
   GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local go build -mod=readonly -o "$audit_dir/traceability" ./tests/model/traceability
   "$audit_dir/traceability"
   ```

When changing workflow control flow, also run focused execution traces for the affected branches and confirm the expected action order and outcome. When changing a validation rule, test representative inputs that should pass and fail.

Fix every error or failed check before claiming completion. If a fix requires approval under the MBSE stage gates, report the exact finding and the approval needed, and leave the task open. In the handoff, report each check’s exit status and any remaining findings.

## Production delivery and coherence

Use **Red/Green test-driven development for every approved implementation slice**. Derive tests from the approved SysML requirements and verification cases. Implement each slice according to the model’s architecture, interfaces, behaviour and lifecycle. Record the expected Red failure on the Linear issue before changing production code for the slice. If a test exposes a gap or conflict in the approved baseline, bring it to the earliest affected MBSE stage. [Implementation tracking](#implementation-tracking)

- **PC-01 — Baseline.** Before Red, record the source snapshot, approved model revision, scope and Linear issue ID. Identify affected use cases, requirements, verification cases, components, callers and contracts. Run the existing suite and record failures and known drift. Check graph and model gaps against source and execution evidence.
- **PC-02 — Placement.** Identify the approved component that owns each affected workflow action or state change. In the execution brief, name the implementation path, dependency changes, affected consumers and checks that cover them. Bring ownership changes to the Architecture stage before coding. [Approved architecture](docs/model-history.md#stage-6-architecture)
- **PC-03 — Shared semantics.** Keep product behaviour in the owning broker subsystem and route governed effects through the Operation Gateway. CLI, MCP and approved library adapters translate inputs and present results. Reuse the canonical owners for requests, defaults, validation, errors and operation metadata.
- **PC-04 — Dependencies.** Preserve approved dependency direction, component APIs and call routes. Obtain Architecture approval for proposed cycles, internal bypasses and boundary changes. Obtain Interfaces approval where contracts are affected.
- **PC-05 — Modularity.** Keep modules cohesive, dependencies explicit and visibility limited to approved consumers. Treat file size as a cue to inspect responsibilities. Split along ownership boundaries and use approved interfaces for cross-component access.
- **PC-06 — Contracts.** Settle shared types, errors, serialised formats, configuration and compatibility against the modelled ports and interface catalog before dependent implementation. Justify new dependencies, build features, packages and abstractions against approved requirements. [Interface catalog](docs/interfaces.md)
- **PC-07 — Scope.** Keep each Red/Green slice complete and reviewable. Limit refactoring to the approved change and authorised prerequisites. Separate behaviour-preserving moves from behaviour changes where practical.
- **PC-08 — Replacement.** Keep one authoritative implementation per behaviour. Migrate affected callers and retire superseded paths. Temporary compatibility paths require an approved reason, an owner, parity tests and a removal condition.
- **PC-09 — Failure behaviour.** For stateful changes, use the approved workflow and lifecycle to derive tests for applicable rejection, timeout, failure, cancellation, retry, concurrency and recovery paths. Assert the observable response, resulting state and any action order that affects the outcome. Preserve identity, confinement, publication and cleanup invariants. Bring proposed resource limits to the Requirements stage.
- **PC-10 — Red, Green and acceptance.**
  - **Red.** Write a test from the approved case’s observable pass criteria. For a confirmed bug, reproduce it with a regression test. Run the test before changing production code, confirm it fails for the expected reason, and record the baseline commit, test diff or revision, command and observed failure on the Linear issue.
  - **Green.** After recording Red, make the smallest approved implementation change that satisfies the test. Rerun the same test with the same acceptance criteria and record the pass against the tested revision. Deliver the test with the passing implementation in the atomic commit.
  - **Acceptance.** Exercise the real core logic at its owning boundary and through affected integrations. Cover invalid inputs, edge cases, failure paths, transport parity and both feature flag states where applicable. Use Stage 8 qualification and Stage 9 verification to identify required product and platform evidence. Run the applicable repository checks and report all failures and checks that could not run. Test should always satisfy requirements and test behaviour. [Stage 8 qualification](docs/stage-8-qualification.md#native-evidence-matrix) · [Stage 9 verification](docs/stage-9-verification.md)
- **PC-11 — Coherence.** Compare the Green implementation against the baseline and approved model for new or worsened responsibility mixing, duplicated semantics, coupling, public exposure and drift. Use ast-metrics mcp tools to refactor the implemented code to satisfy the ast-metrics ruleset of the repository.
- **PC-12 — Evidence.** Bind Red to the baseline and its test revision. Bind Green, integration results and independent review to the final source snapshot, model revision and tested build. Record reproducible commands, relevant environment, exit statuses and observed outcomes. Rerun affected checks and focused review when their inputs change.
- **PC-13 — Review.** Have an independent reviewer confirm that Red demonstrated the intended gap and Green met the same acceptance criteria. Review correctness, placement, dependency changes, shared contracts, callers, replacement cleanup and failure behaviour on the final snapshot. Resolve confirmed defects before handoff.
- **PC-14 — Handoff.** Record changed boundaries and contracts, acceptance results by verification case, evidence links, open qualification and recovery limits. Reconcile the model approval record, interface catalog and linked Linear issues. Preserve the engineer’s Stage 10 validation and the applicable closure, merge and release gates.

## Git delivery

- For requested code changes, review the scoped diff and use **atomic Conventional Commits**. Each commit contains one coherent, independently revertible change and leaves applicable checks passing.
- Gate new feature behaviour behind a **feature flag** that defaults off until rollout is approved. Verify both flag states and record the flag owner and removal condition in the PR.
- Push the branch and open a PR. Target `main` for bug fixes based on `main`. Target `dev` for new features and large refactors, and verify them there before promoting them to `main` through a PR.
- Use a PR for changes to authoritative architecture, including model-only changes. Give each PR a clear title and summary, the approved model or spec path and revision and acceptance evidence. Link corresponding Linear issues and record the PR on them.
- Merge or release only after applicable repository, CI, PR review and publication checks pass. Preserve the existing MBSE approval and verification gates.

<!-- codebaseGraph:start -->
## codebaseGraph workflow
- Treat the repo-local `.codebaseGraph` graph as the project operating source of truth. It is prohibited to read the code source before you find the target files using the graph.
- Prefer the `codebase_graph` MCP server tools over shell commands whenever they are exposed in the current agent session.
- AI agents receive block output by default for graph CLI and MCP tools; request `output_format: "json"` or `include_structured_content: true` only for tests, APIs, or explicit structured-payload debugging.
- Use MCP `graph_search` with `layer: "semantic"`, `detail: "slim"`, and `context_limit: 1` before answering entity, relationship, or repository-structure questions and before coding tasks.
- Repository-local agent hooks may inject bounded `graph_health` and semantic `graph_search` results for each non-empty prompt. Treat this context as advisory; hook failures fail open after a short deadline and never authorize, deny, or rebuild anything.
- Automatic hook context is only orientation. Before edits or architectural conclusions, call `graph_context` explicitly with `change_impact`, `dependencies`, `callgraph`, or `runtime` as appropriate.
- Use MCP `graph_context` with `layer: "semantic"`, `profile: "<profile>"`, `detail: "slim"`, and `context_limit: 2` when semantic relationships or nearby evidence matter; useful profiles include `definitions`, `dependencies`, `callgraph`, `docs`, `runtime`, and `change_impact`.
- For parse-tree, grammar-field, source-construct, or Tree-sitter node questions, first use MCP `graph_syntax` with the file language, then use `graph_search` with `layer: "syntax"` to find `SyntaxCapture` nodes.
- Use MCP `graph_context` with `layer: "syntax"` only for a `SyntaxCapture` result, passing its `node_id` and `node_type: "SyntaxCapture"`; follow ordered `SyntaxChild` rows through `field_name` and `child_index`.
- Use `layer: "hybrid"` only when semantic relationships and syntax structure are both needed; hybrid search returns semantic matches before syntax matches.
- For architecture orientation, use MCP `graph_architecture_queries`, then execute selected read-only statements with MCP `graph_query`.
- Use MCP `graph_schema` or `graph_query_helpers` before writing raw graph queries, and keep `graph_query` read-only.
- If MCP tools are unavailable, fall back to CLI: `codebase-graph codebase-search <query> --layer semantic --no-refresh --detail slim --context-limit 1`, `codebase-graph codebase-context <query> --layer semantic --profile <profile> --no-refresh --detail slim --context-limit 2`, `codebase-graph syntax <language>`, `codebase-graph codebase-search <query> --layer syntax --no-refresh --detail slim --context-limit 1`, `codebase-graph codebase-context --node-id <id> --node-type SyntaxCapture --layer syntax --no-refresh --detail slim --context-limit 2`, `codebase-graph codebase-context <query> --layer hybrid --profile <profile> --no-refresh --detail slim --context-limit 2`, `codebase-graph codebase-architecture-queries`, `codebase-graph graph-query "<statement>"`, `codebase-graph schema`, and `codebase-graph query-helpers`.
- Initialize the graph once per checkout using `.codebaseGraph/config.json` as its checkout-local configuration. The MCP server watches the repo and refreshes automatically. Use `codebase-graph build --mode full` only for explicit manual rebuilds.
<!-- codebaseGraph:end -->
