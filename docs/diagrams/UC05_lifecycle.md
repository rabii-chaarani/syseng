# UC05 · Source-generation invocation lifecycle

Stage 5.2, Revision A. One instance retains the first request dispatched to it and the reply from one execution of the approved Stage 5.1 workflow.

```mermaid
stateDiagram-v2
    state "Awaiting submission" as awaitingSubmission
    state "Evaluating" as evaluating
    state "Delivered" as delivered
    state "Delivered incomplete" as deliveredIncomplete
    state "Blocked" as blocked
    [*] --> awaitingSubmission
    awaitingSubmission --> evaluating : Submit and retain request
    evaluating --> delivered : Files present, incomplete flag false
    evaluating --> deliveredIncomplete : Files present, incomplete flag true
    evaluating --> blocked : Zero files, blockers present
    note right of evaluating
        Run the approved workflow once on entry.
        Retain its reply before taking a transition.
    end note
```

| Terminal state | Retained result | Verification |
|---|---|---|
| Delivered | All supported files, their language and any remaining implementation. A stub-only result reaches this state if every part can produce files. | VC-UC05-01 |
| Delivered incomplete | Independently supported files and remaining implementation, plus the affected parts and unresolved dependencies for gaps that prevent even a stub. | VC-UC05-01 and VC-UC05-02 |
| Blocked | Zero files. For unusable inputs, report each input blocker. For usable inputs, distinguish all parts blocked from an empty generation scope. | VC-UC05-02 and VC-UC05-03 |

Only the awaiting state accepts a submission. After the workflow completes, file presence separates delivery from blocking and the incomplete flag separates the two delivery outcomes. Each terminal state retains the original reply. A corrected submission starts another instance. The modeled guards cover the replies produced by the approved workflow. Internal generator faults and timeouts have no specified recovery policy.

The native traces exercise nine instances and both first-dispatch orders. Three additional submissions target occupied instances, one in each terminal state. The checks inspect all retained reply fields after every send, including earlier blocked replies alongside their corrected submissions. They verify declared dispatch order and do not measure simultaneous ingress.

[Lifecycle model](../../model/behaviour/state_machines/UC05_lifecycle.sysml) · [Approved workflow diagram](UC05_workflow.md) · [Lifecycle traces](../../tests/model/verificationcontrols/uc05_test.go)
