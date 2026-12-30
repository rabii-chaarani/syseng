# UC06 · Investigation invocation lifecycle

Stage 5.2 revision A. Each independent submission gets its own invocation and response. Dispatch binds a request and its feature evidence to that invocation.

```mermaid
stateDiagram-v2
    state "Awaiting submission" as awaitingSubmission
    state "Investigating" as investigating
    state "Clarification returned" as clarificationReturned
    state "Context returned" as contextReturned
    [*] --> awaitingSubmission
    awaitingSubmission --> investigating : First dispatch to this instance
    investigating : On entry, run the approved workflow once
    investigating : Capture context and clarification on completion
    investigating --> clarificationReturned : Clarification present and context absent
    investigating --> contextReturned : Context present and clarification absent
```

| Terminal state | What the engineer receives |
|---|---|
| Clarification returned | The specific reason for a missing, unmatched, or ambiguous selection. A corrected submission starts a fresh invocation. |
| Context returned | The established actions, outcomes, function links, gaps and supported symptom comparisons. A context item can carry only gaps when all diagnostic evidence is missing. |

**Dispatch and guards.** Only the initial waiting state accepts a submission. Extra deliveries to an occupied instance leave its accepted input and retained response intact. Both terminal states are reachable. Their guards are mutually exclusive. Both outputs present or both absent would leave the invocation in Investigating and fail the expected transition trace.

**Evidence.** The focused driver runs eight independent invocations, checks one workflow route and retained reply per instance, and exercises both orders of two different payloads delivered to the same receiver. It checks exact clarification reasons, partial and empty evidence, and supported, unsupported and absent symptoms. The driver observes extra deliveries after completion. The absence of an event transition while Investigating is checked from the model structure.

[Lifecycle model](../../model/behaviour/state_machines/UC06_lifecycle.sysml) · [Approved workflow](UC06_workflow.md) · [Verification cases](../../model/verification/UC06_verification.sysml) · [Lifecycle traces](../../tests/model/verificationcontrols/uc06_test.go)
