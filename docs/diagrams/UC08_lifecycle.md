# UC08 · Lifecycle of a scenario exercise

Stage 5.2 model revision A. Submission creates one invocation with a fixed model, scenario and input set. The approved workflow runs once. The machine retains both returned fields before choosing a terminal state.

```mermaid
stateDiagram-v2
    state "Evaluating" as evaluating
    state "Blocked before start" as blockedBeforeStart
    state "Completed" as completed
    state "Interrupted" as interrupted
    [*] --> evaluating
    evaluating --> blockedBeforeStart : Reason only
    evaluating --> completed : Observation record only
    evaluating --> interrupted : Reason and observation record
    note left of evaluating
        Run the approved workflow once.
        Retain its reply.
        Then evaluate the three guards.
    end note
```

| Transition | What the engineer receives | Verification |
|---|---|---|
| Blocked before start | The first applicable startup blocker. Scenario execution never began. | VC-UC08-02 |
| Completed | This run’s observation record, including action order, state changes and outputs where defined. | VC-UC08-01 |
| Interrupted | The actual stop cause and this run’s observations up to the stop. An interruption before the first observation still supplies an empty record. | VC-UC08-03 |

All three guards test field presence. An empty record counts as present. A completed workflow returning neither field violates its contract and enables no terminal transition. Each terminal state retains its reply. A corrected or concurrent submission creates a separate invocation.

[State machine](../../model/behaviour/state_machines/UC08_lifecycle.sysml) · [Approved workflow diagram](UC08_workflow.md) · [Go-native executable lifecycle traces](../../tests/model/uc08lifecycle/main.go)

Run from the repository root with OpenSysML v0.13.0:

```sh
go run ./tests/model/uc08lifecycle --model-root . --sysml /opt/homebrew/bin/sysml
```
