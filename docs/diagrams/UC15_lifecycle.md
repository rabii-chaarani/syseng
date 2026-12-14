# UC15 attempt lifecycle · Stage 5.2 revision B

One observed attempt creates one lifecycle instance. A retry, including an identical repeat, gets a fresh instance and current admission evidence.

```mermaid
stateDiagram-v2
    [*] --> Evaluating : Attempt occurs
    Evaluating : Run EnforceOperationWorkflow once on entry
    Evaluating --> Blocked : Workflow returns a blocker report
    Evaluating --> CompletedAfterPass : Workflow returns passed
    Blocked : Retain attempt ID and full report · zero effects
    CompletedAfterPass : Retain attempt ID, pass reply and ordered effect outcomes
```

The workflow issues the admission reply before processing effects. For each proposed effect it checks the conditions governing that effect, then checks independent rules if the pass still applies. The lifecycle captures the completed workflow outputs before selecting its terminal state. A pass with zero effects or only suppressed effects reaches CompletedAfterPass.

The engineer approved the revision B encoding correction for repeated outcomes. Two successful effects retain two ordered entries. A multipart trace also checks success, stale pass, then success in the original order.

[State machine](../../model/behaviour/state_machines/UC15/UC15_lifecycle.sysml) · [Approved workflow diagram](UC15_workflow.md) · [Focused state traces](../../tests/model/check_uc15_lifecycle.py)
