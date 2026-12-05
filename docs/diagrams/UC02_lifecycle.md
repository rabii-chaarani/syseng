# UC02 request lifecycle

The engineer approved the revised Stage 5.2 lifecycle on 5 December 2026. Each receiver handles one call at a time. On entry to **Evaluating**, it runs the approved Stage 5.1 workflow once. The last accepted request record determines the next state. The filled circle marks initial entry into **Awaiting submission**.

```mermaid
stateDiagram-v2
    state "Awaiting submission" as awaitingSubmission
    state "Evaluating" as evaluating
    state "Awaiting selection correction" as awaitingCorrection
    state "Awaiting planning rules" as awaitingRules
    state "Awaiting save retry" as awaitingSave
    state "Closed" as closed

    [*] --> awaitingSubmission : Receiver starts
    awaitingSubmission --> evaluating : New submission
    awaitingSubmission --> evaluating : Unknown-ID follow-up
    evaluating --> awaitingSubmission : No accepted request

    evaluating --> awaitingCorrection : Selections need correction
    awaitingCorrection --> evaluating : Follow-up received
    evaluating --> awaitingRules : Rules absent or unresolved
    awaitingRules --> evaluating : Follow-up received
    evaluating --> awaitingSave : Candidate retained after save failure
    awaitingSave --> evaluating : Follow-up received

    evaluating --> closed : Retained request is closed
    closed --> evaluating : Follow-up received for closed ID
```

A refusal preserves the last accepted record and returns the receiver to its prior state. Closure follows a successful plan return, an unavailable revision, or a blocking planning gap. If two save retries arrive together, each sees the result of the preceding call. Once one succeeds, the other receives a refusal.

[SysML state machine](../../model/behaviour/state_machines/UC02/UC02_lifecycle.sysml) · [Stage 5.1 workflow diagram](UC02_workflow.md)
