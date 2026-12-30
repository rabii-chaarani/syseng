# UC10 · Verify linked implementation behaviour

**Stage 5.1, revision B.** The engineer selects the behaviour and verification case. The build comes from the verification context. Each path returns one reply for this attempt.

```mermaid
flowchart TD
    select["Receive selected behaviour and case"] --> resolve{"Exactly one matching resolution?"}
    resolve -->|Zero or multiple| selection["Report unresolved selection"]
    resolve -->|One| available{"Links, case, check and build available?"}
    available -->|No| missing["Report missing prerequisite"]
    available -->|Yes| launch{"Prerequisites still available at launch?"}
    launch -->|No| lost["Report launch blocker"]
    launch -->|Yes| start["Start the corresponding check on the linked functions in the selected build"]
    start --> collect["Collect observations and actual build when the check ends normally or early"]
    collect --> assess["Assess this execution against the selected case criteria"]
    assess --> identity{"Actual tested build matches selected build?"}
    identity -->|Unknown or different| provenance["Report build attribution cause"]
    identity -->|Yes| decisive{"Do the observations establish a verdict?"}
    decisive -->|Insufficient evidence| partial["Report why evidence is insufficient"]
    decisive -->|Criteria met| pass["Return pass"]
    decisive -->|Criteria establish failure| fail["Return fail"]
    pass --> evidence["Include this execution's observations, selected case model revision and actual tested build"]
    fail --> evidence
    selection --> inconclusive["Return inconclusive with cause and all available observations from this attempt"]
    missing --> inconclusive
    lost --> inconclusive
    provenance --> inconclusive
    partial --> inconclusive
```

An early stop can produce a conclusive verdict. A normal end can still leave insufficient evidence. The focused traces check both paths and distinguish a failure established by the case criteria from an attempt that could not establish a verdict.

[Workflow](../../model/behaviour/workflows/UC10/UC10_workflow.sysml) · [Launch and execution](../../model/behaviour/workflows/UC10/UC10_execution.sysml) · [Verdict and evidence](../../model/behaviour/workflows/UC10/UC10_report.sysml) · [Focused traces](../../tests/model/verificationcontrols/uc10_test.go)
