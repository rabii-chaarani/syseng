# UC07 · Standalone design-review lifecycle

**Stage 5.2 revision A.** Starting a review creates an invocation bound to one selected model. Both terminal states retain that selection and the completed reply.

```mermaid
stateDiagram-v2
    state "Reviewing" as reviewing
    state "Review presented" as reviewPresented
    state "Blocker reported" as blockerReported
    [*] --> reviewing : Start review of selected model
    reviewing --> reviewPresented : Material present, blocker absent
    reviewing --> blockerReported : Blocker present, material absent, both gap lists empty
    note right of reviewing
        On entry, run the approved workflow once.
        On return, retain all four outputs together.
        Then evaluate the two guards.
    end note
```

| State reached | Observable result | Verification |
| --- | --- | --- |
| Review presented | The engineer receives the selected model’s supported material, missing design elements and missing criteria links. Each gap list can be empty. A readable selection with no resolved content still returns a review. | VC-UC07-01 covers presentation and selection. VC-UC07-02 covers gaps. |
| Blocker reported | The engineer receives the specific read blocker. Material is absent and both gap lists are empty. | VC-UC07-02 covers the unreadable selection. |

The guards read the retained reply only after workflow completion. Before capture neither guard can fire. Each approved workflow path enables exactly one guard. Both endpoints are reachable and have no outgoing transitions.

Two starts create independent invocations. After access is restored, a fresh review can succeed while the earlier invocation retains its blocker. The engineer’s later judgment about design fit is outside this lifecycle.

The focused check exercises eight selections in forward and reverse order. Scheduled starts expose workflow execution, reply capture, and terminal entry in the trace. Directly instantiated reviews expose the retained values of all eight coexisting invocations after execution.

[Modeled state machine](../../model/behaviour/state_machines/UC07_lifecycle.sysml) · [Approved workflow diagram](UC07_workflow.md) · [Focused lifecycle checks](../../tests/model/verificationcontrols/uc07_test.go)
