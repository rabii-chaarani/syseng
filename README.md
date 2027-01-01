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

On the enrolled Apple silicon pilot, run `syseng workspace` with the
signed, workspace-enabled build. It opens the browser after local
authentication. The launcher requires the [pinned project and qualification](docs/interfaces.md#standalone-scenario-agreement).
Keep `SYSENG_ENABLE_WORKSPACE=1` enabled for the viewer and the agent host.

- **Refresh design** reads the enrolled revision and its approved inputs.
  If the revision changes during conversion, refresh again.
- **Model from code** prepares a scoped request for the enrolled agent.
  Copy the request into that host, then refresh to inspect citations and gaps.
- **Approval points** lets you customise either preset or clear all points.
  Saving requires separate engineer confirmation. Adding a review can reopen
  affected automatic decisions. The two Behaviour steps, scenario agreement
  and final acceptance are independently selectable.
- **Traceability** follows links in the loaded model. Code correspondence
  additionally requires a [protected evidence provider](docs/interfaces.md#graphical-workspace).

The local viewer on all three platforms supports file import and visualisation.
The enrolled launcher still needs signed installation testing. Moving from a
saved plan to source changes requires a protected executor and independent
test evidence supplied by the host.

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
