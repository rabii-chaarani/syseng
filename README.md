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

### Preview the viewer

Run these commands from the repository root with Node.js 26 and npm.

```sh
npm --prefix src/Syseng/workspace ci
npm --prefix src/Syseng/workspace test
npm --prefix src/Syseng/workspace run dev
```

Choose **Open files** and select an OpenSysML API JSON export. Switch
between **Architecture** and **Behaviour** to follow component links,
actions and state machines. Use **Back** to return to a previous element.
The preview allows you to try the approval presets. Direct SysML conversion
and saving project settings require the local host.

Both workflows use [traceability (UC09)](model/use_cases/UC09.sysml) to
follow a model action to its implementation or a function back to the model.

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
