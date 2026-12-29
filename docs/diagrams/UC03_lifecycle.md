# UC03 invocation lifecycle · Stage 5.2 state report

The engineer approved UC03 Stage 5.2 revision A on 30 November 2026. One state-machine instance evaluates one submission in setup or comparison mode. The engineer approved the Stage 5.1 workflow on 30 November 2026. The lifecycle delegates component selection and category assessment to that workflow.

```mermaid
stateDiagram-v2
    state "Awaiting submission" as awaitingSubmission
    state "Evaluating" as evaluating
    state "Structure returned" as structureReturned
    state "Failure reported" as failureReported

    [*] --> awaitingSubmission
    awaitingSubmission --> evaluating : First request dispatched
    evaluating --> structureReturned : Structure present, failure absent
    evaluating --> failureReported : Failure present, structure absent
```

| State | Work and observable outcome |
|---|---|
| Awaiting submission | A fresh instance starts here with empty request and result slots. On the first request, it retains the submitted model, selection and intended use. |
| Evaluating | On entry, run the approved workflow once. Retain both output pins from the completed run before selecting a terminal state. |
| Structure returned | Retain the five model-derived memberships and their intended use. A confirmed-empty category is present with zero entries. |
| Failure reported | Retain only the workflow’s report. An unreadable model gives its reason. A failed selection gives the reason and selection. Incomplete category evidence gives the reason and every unresolved category. |

**Competing submissions and recovery.** For two submissions dispatched to one instance, the first dispatched owns the result. The second has no enabled transition, produces no additional reply and preserves the first result. An independent call or a retry uses a fresh instance with its own model and selection. The previous invocation remains observable in its terminal state.

**Reachability and guards.** All four states are reachable. Both result states are intentional endpoints. The two completion guards are mutually exclusive. If a future workflow produced both outputs or neither, the machine would remain in Evaluating. The approved workflow and focused traces establish exactly one output on its modeled branches. The approved UC03 contract defines no cancellation or deadline event.

**Verification.** VC-UC03-01 covers the returned structure, VC-UC03-02 the failure report, and VC-UC03-04 the independent retry. VC-UC03-03 applies to both terminal paths. Execution against running software is still needed at Stage 9 to establish absence of writes to the working model and source repository.

The focused state checks drive 13 instances per mode, inspect retained replies and confirm the transition sequence. They exercise both dispatch orders for distinguishable submissions, corrected selections, replacement models and a retry with a persistent and a newly unresolved category.

[SysML lifecycle](../../model/behaviour/state_machines/UC03_lifecycle.sysml) · [Approved workflow](../../model/behaviour/workflows/UC03/UC03_workflow.sysml) · [Executable lifecycle checks](../../tests/model/verificationcontrols/uc03_test.go)
