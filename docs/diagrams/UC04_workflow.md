# UC04 · Generate the initial repository scaffold

Stage 5.1, revision A. When the engineer requests repository setup, the agent submits the SysML model. Each terminal node is the reply for that invocation.

```mermaid
flowchart TD
    submit(["Agent submits one model"]) --> readModel["Read the submitted model"]
    readModel --> readRoute{"Read succeeded?"}
    readRoute -->|No| reportReadBlocker(["Return the specific read diagnostic<br/>without a scaffold"])
    readRoute -->|Yes| determineLayout["Determine layout from modelled components"]
    determineLayout --> layoutRoute{"Layout determined?"}
    layoutRoute -->|No| reportLayoutBlocker(["Return the specific layout diagnostic<br/>without a scaffold"])
    layoutRoute -->|Yes| deriveScaffold["Build directory placements from enclosing<br/>component names and each component's own name"]
    deriveScaffold --> returnScaffold(["Return scaffold to the agent for setup"])
```

After either diagnostic, the agent can submit a corrected model as a new invocation. Processing starts at the top and reads the corrected submission.

[SysML workflow](../../model/behaviour/workflows/UC04_workflow.sysml) · [Focused execution traces](../../tests/model/verificationcontrols/uc04_workflow_test.go)
