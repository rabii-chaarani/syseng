# UC09 invocation lifecycle · Stage 5.2 revision B

One instance is created for each submission. Its selection, endpoints and candidate links are bound on creation. Its retained reply is initially absent.

```mermaid
stateDiagram-v2
    state "Evaluating" as evaluating
    state "Answered" as answered
    [*] --> evaluating : Invocation created with inputs
    evaluating --> answered : Entry complete and retained reply present
    note right of evaluating
        Run TraceSelectionWorkflow once.
        Retain the exact reply as the final entry action.
    end note
    note right of answered
        The reply remains available to the caller.
        A corrected submission starts a fresh instance.
    end note
```

| Workflow result | Retained reply in Answered | Verification |
|---|---|---|
| Function or action with established links | Exact corresponding actions or functions | VC-UC09-01 |
| Zero or multiple matching endpoints | Submitted selection requiring clarification | VC-UC09-02 |
| Resolved item with no qualifying links | Gap for the selection, with an outside-scope indication only when established | VC-UC09-02 |

Every modeled outcome reaches both states. The only completion guard tests presence of the retained reply. Answered has no outgoing transitions. Independent submissions, including corrections, can keep separate observable replies for the same selection key.

The focused driver creates eight live instances in each of two orders. It checks the workflow branch, the retained reply identity read by the guard, entry into Answered, and all four reply fields after every instance has answered and simulated time has advanced. OpenSysML executes these blocking entry actions serially during instantiation. The test exercises overlapping instance lifetimes; simultaneous execution inside two entry actions remains untested.

[Lifecycle model](../../model/behaviour/state_machines/UC09_lifecycle.sysml) · [Approved workflow order](UC09_workflow.md) · [Lifecycle traces](../../tests/model/verificationcontrols/uc09_lifecycle_test.go)
