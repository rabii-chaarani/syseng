# Syseng

Syseng helps engineers turn a problem or an existing codebase into a
SysML v2 system model. It links stakeholder needs to requirements, design
decisions and verification cases.

## Start with a design or a codebase

- [Design a system (UC01)](model/use_cases/UC01.sysml) starts in your agent host.
  Describe the problem there. The agent calls `syseng_design` through the
  Syseng MCP server and conducts the interview in the host.
- [Model an existing codebase (UC14)](model/use_cases/UC14.sysml) examines
  a selected revision and scope without changing the source. It distinguishes
  observed behaviour from the engineer’s intent.

Use the graphical workspace to inspect an existing model. Switch between
Architecture and Behaviour to follow connections from components and
interfaces to workflows and state machines. In **Approval points**, choose
**Human approval** for every decision or **Autonomous** for stakeholder
needs and use cases. Customise either preset or clear every point.
Validation and simulation still apply.

Both workflows use [traceability (UC09)](model/use_cases/UC09.sysml) to
follow a model action to its implementation or a function back to the model.

## Graphical workspace

The SolidJS and SUID client shares one workflow map and list on Linux,
Windows and macOS. The [workspace sequence](model/behaviour/workflows/UC01/UC01_workspace_order.sysml)
groups **5.1 Workflow order** and **5.2 Model workflow state machine**
under **5 Behaviour**. Planning and implementation follow final validation.
Scenario agreement is a separate approval point within validation.

Build and test the embedded client from the repository root with Node,
npm and Go 1.27.4.

```sh
npm --prefix src/Syseng/workspace ci
npm --prefix src/Syseng/workspace test
npm --prefix src/Syseng/workspace run build
go test -tags workspace ./tests/workspace
```

### Open SysML sources

Install OpenSysML 0.13.0 and build the client above. Set
`SYSENG_ENABLE_WORKSPACE=1` in your shell. On macOS also set
`SYSENG_ENABLE_MACOS_WORKER=1`. On Windows set
`SYSENG_ENABLE_WINDOWS_WORKER=1`. Run the viewer from the repository root.

```sh
go run -tags workspace ./src/Syseng/cmd/syseng-viewer
```

Open the private link printed in the terminal. Choose **Open folder** and
select this repository’s `model` directory for the full system. **Open files**
accepts one or more `.sysml` files or a single SysML API JSON export.
Include every imported package. The local viewer runs OpenSysML on private
copies and removes the temporary JSON after reading it. The standalone
viewer previews approval presets without changing a project.

For a layout preview, run `npm --prefix src/Syseng/workspace run dev`.
The preview lets you explore the map and change a draft selection. It has
no broker connection and cannot save changes.

### Connected workspace

The `workspace` build tag embeds the compiled assets. With
`SYSENG_ENABLE_WORKSPACE=1`, an authenticated launcher calls
[`ServeWorkspace`](src/Syseng/workspace_host.go) with an enrolled project
engineer. Open the one-use local link returned through the launch channel
and keep it out of logs. Reopening the workspace requires a fresh link.

- **Approval points** shows all 15 decisions. Human approval selects all
  points. Autonomous selects stakeholder needs and use cases. Select any
  combination or choose **Clear all** for zero human reviews. The two
  Behaviour steps are independently selectable. Validation still applies.
- **Save changes** requires an independent engineer confirmation channel
  and an idle project. Without that channel, settings are read-only.
  A stale revision requires a refresh before saving.
- **Traceability** supports action-to-function and function-to-action
  lookup when the launcher supplies a protected UC09 lookup and enables
  both `SYSENG_ENABLE_TRACE=1` and `SYSENG_ENABLE_REVIEW_EVIDENCE=1`.
  Enter the model snapshot, model entry, repository snapshot and endpoint.
  A missing link is distinct from a request to clarify the endpoint.

The installed launcher, native platform qualification and end-to-end design
execution are pending. The saved policy does not yet drive existing standalone
designs. The browser alone cannot authorise a decision.

## Explore the repository

- [System model](model/system_model.sysml) and [stakeholder needs](model/needs/needs.sysml)
- [Architecture diagram](docs/diagrams/syseng-architecture.html) and [interface catalog](docs/interfaces.md)
- [Development setup](docs/codex-cloud.md) and [model history](docs/model-history.md)

## Check the model

Run these commands from the repository root with Go and OpenSysML on your path.

```sh
python3 tests/model/check_model.py
go test -count=1 ./tests/model/interfaceaudit
go test -count=1 ./tests/model/verificationcontrols -run '^(TestInterfaceBoundaries|TestPlanningInterfaceProjection)$'
audit_dir=$(mktemp -d)
GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local go build -mod=readonly -o "$audit_dir/traceability" ./tests/model/traceability
"$audit_dir/traceability"
```

## Document queries

Run the UC01 requirement coverage and positive satisfaction queries from the repository root with the full model loaded.

```sh
find model -type f -name '*.sysml' -print0 |
  xargs -0 sysml -warnings-as-errors \
    -run-query 'SysengUC01Queries::RequirementCoverage root=SysengUC01Requirements' \
    -run-query 'SysengUC01Queries::PositiveSatisfactions root=SysengModel' \
    tests/model/UC01_checks.sysml.txt
```
