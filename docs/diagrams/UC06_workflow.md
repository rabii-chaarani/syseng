# UC06 · Investigate a failing feature

Stage 5.1 workflow order, revision A. One engineer request produces either a clarification reason or an investigation result.

```mermaid
flowchart TD
    R(["Engineer submits a feature selection and any symptoms"]) --> P{"Selection present?"}
    P -->|No| M(["Return ‘missing selection’"])
    P -->|Yes| F["Find features matching the selection"]
    F --> N{"How many matches?"}
    N -->|Zero| U(["Return ‘no matching feature’"])
    N -->|Multiple| A(["Return ‘ambiguous selection’"])
    N -->|One| S["Select this feature and use its current evidence"]
    S --> C["Compare supplied symptoms with expected outcomes<br/>Keep each relationship supported by this feature’s evidence"]
    C --> B["Assemble actions, expected outcomes, function links,<br/>identified gaps and supported comparisons"]
    B --> E(["Return investigation context"])
```

A request without symptoms, or with symptoms the evidence cannot relate to an expected outcome, returns an empty comparison list. Partial evidence can still support a comparison. When all diagnostic evidence is missing, the reply identifies the gaps and returns empty lists for the unavailable context.

[Workflow](../../model/behaviour/workflows/UC06/UC06_workflow.sysml) · [Selection](../../model/behaviour/workflows/UC06/UC06_selection.sysml) · [Context assembly](../../model/behaviour/workflows/UC06/UC06_context.sysml) · [Focused traces](../../tests/model/verificationcontrols/uc06_test.go)
