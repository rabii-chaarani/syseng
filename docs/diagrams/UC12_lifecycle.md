# UC12 invocation lifecycle · Revision A

One submitted change and repository state create one assessment invocation.

```mermaid
stateDiagram-v2
    [*] --> Assessing : Invocation created with submitted pair
    state "assessing" as Assessing
    state "completeReported" as Complete
    state "partialReported" as Partial
    Assessing --> Complete : Report retained and incomplete is false
    Assessing --> Partial : Report retained and incomplete is true
    note right of Assessing
        On entry, run the approved workflow once.
        Resolve inputs, assess dependencies, return reply.
        Retain that exact reply after the workflow finishes.
    end note
```

Both reported states are terminal. A complete report can have zero impacts. A partial report names unresolved targets or relations and retains every established impact and its downstream evidence. If no impact can be established, the partial report still names the gap.

Clarification creates a second invocation with its own submitted pair. Once the second invocation finishes, each invocation retains its own report.

[Lifecycle model](../../model/behaviour/state_machines/UC12/UC12_lifecycle.sysml) · [Approved workflow diagram](UC12_workflow.md) · [Focused lifecycle traces](../../tests/model/check_uc12_lifecycle.py)
