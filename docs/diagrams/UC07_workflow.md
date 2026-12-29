# UC07 · Review an existing design

Stage 5.1 workflow order, revision B. The engineer selects an existing model and starts a standalone review. An active design or change approval is optional.

```mermaid
flowchart TD
    start(["Engineer starts a review of the selected model"]) --> read["Read the selected model"]
    read --> route{"Did the read produce a blocker?"}
    route -->|Yes| blocked(["Return the specific blocker to the engineer"])
    route -->|No| resolve["Resolve architecture, interfaces, applicable needs,<br/>requirements, constraints and established links"]
    resolve --> gaps["Identify missing design elements and missing criteria links"]
    gaps --> present(["Present the resolved material and both gap lists"])
```

The engineer uses the returned material to judge design fit. A readable selection follows the same action order for each of these outcomes.

| What the selected model supports | What the engineer receives |
| --- | --- |
| All expected elements and links resolve | The review material and two empty gap lists. |
| A design element, a criteria link, or both are missing | All resolved material and the specific missing entries in their respective lists. |
| No material resolves | An empty review with any gaps evidenced by the model, its applicable criteria, or its references. |

Resolved references may cross model files. Each reported element and link must be supported for the selected model. The unreadable branch ends with the blocker and returns no review.

[SysML workflow](../../model/behaviour/workflows/UC07_workflow.sysml) · [Executable branch traces](../../tests/model/verificationcontrols/uc07_test.go)
