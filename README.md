# Syseng

Syseng helps engineers turn a problem or an existing codebase into a
SysML v2 system model. It links stakeholder needs to requirements, design
decisions and verification cases.

## Start with a design or a codebase

- [Design a system (UC01)](model/use_cases/UC01.sysml) starts with an
  interview about the problem, the people affected and the outcomes they need.
- [Model an existing codebase (UC14)](model/use_cases/UC14.sysml) examines
  a selected revision and scope without changing the source. It distinguishes
  observed behaviour from the engineer’s intent.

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

The `workspace` build tag embeds the compiled assets. When
`SYSENG_ENABLE_WORKSPACE=1`, an authenticated launcher can call
[`ServeWorkspace`](src/Syseng/workspace_host.go) with a project-bound
engineer and a live enrollment check. It returns a one-use local link
through the launch channel. Keep the link out of logs. The paired tab
can read current approval settings. Reopening a tab requires a fresh link.
The browser cannot approve changes. The installed CLI launch path and
native qualification are still pending.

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
