# UC14 · Lifecycle of one codebase modelling invocation

**Stage 5.2, revision B, approved under engineer delegation on 30 November 2026.** Dispatch binds one scoped examination and an ordered transcript of draft submissions. Each invocation runs the approved Stage 5.1 workflow once.

```mermaid
stateDiagram-v2
    state "Ready" as ready
    state "Running" as running
    state "Blocked" as blocked
    state "Evidence returned" as evidenceReturned
    state "Review delivered" as reviewDelivered

    [*] --> ready
    ready --> running : Dispatch examination and submissions
    running --> blocked : Result captured, evidence absent
    running --> evidenceReturned : Result captured, evidence present, zero presentations
    running --> reviewDelivered : Result captured, evidence present, one or more presentations
```

**Completion trigger.** In Running, the workflow examines the requested version and scope, then processes submitted drafts in order. Its final action in the lifecycle captures evidence, clarification and presentations in one `CompletedRun`. Creating this result enables exactly one terminal transition. Empty evidence before capture cannot end the run.

| Terminal state | What the engineer can observe | Verification |
|---|---|---|
| Blocked | Each examination blocker and the information needed to resolve it. Clarification starts a fresh invocation. | VC-UC14-02 |
| Evidence returned | Examined revision, cited evidence, and any gaps. The transcript contained zero submitted drafts. | VC-UC14-01, VC-UC14-03 |
| Review delivered | The same evidence plus one ordered receipt per submission. Each receipt retains the exact contents, verdict, applicable findings and any blocker for an incomplete verdict. | VC-UC14-01, VC-UC14-03, VC-UC14-04 |

**Review delivery and acceptance.** Delivery records what was presented. Engineer acceptance is a separate decision. Repeated submissions in the transcript each receive a receipt, including two submissions with identical contents. An additional dispatch to an occupied instance cannot overwrite its result.

**Focused evidence.** Seven native state-machine traces check both transitions of each run, action order, completion after capture and retained outputs. They cover inaccessible and ambiguous requests, simultaneous blockers, fresh examination, complete and partial evidence without a draft, repeated submissions, and delivery after failed or incomplete validation. [Lifecycle model](../../model/behaviour/state_machines/UC14_lifecycle.sysml) · [Focused traces](../../tests/model/verificationcontrols/uc14_test.go) · [Approved workflow diagram](UC14_workflow.md)
