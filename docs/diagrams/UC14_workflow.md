# UC14 · Model an existing codebase

**Stage 5.1, revision B.** The engineer identifies the scope. The agent identifies the code revision and asks Syseng for evidence. A clarified request starts a fresh examination. A corrected draft starts a new validation attempt within the same review.

```mermaid
flowchart TD
    request["Agent requests evidence for a revision and scope"] --> admit{"Snapshot accessible and scope clear?"}
    admit -->|No| blocked["Syseng reports each blocker and the information needed"]
    blocked --> clarify["Agent asks engineer for access or clarification. Attempt ends."]
    clarify -. Fresh request after clarification .-> request
    admit -->|Yes| evidence["Syseng returns examined version, cited evidence and any gaps"]
    evidence --> gaps{"Unresolved elements?"}
    gaps -->|Yes| partial["Agent drafts supported portions and records gaps and evidence needed"]
    gaps -->|No| full["Agent drafts the supported model"]
    full --> available{"Initial submission available?"}
    partial --> available
    available -->|No| stop["Evidence returned. No validation or presentation."]
    available -->|Yes| submit["Agent submits exact draft contents to Syseng"]
    submit --> violation{"Checks establish a violation?"}
    violation -->|Yes| failed["Failed"]
    violation -->|No| complete{"All applicable checks succeeded?"}
    complete -->|Yes| passed["Passed"]
    complete -->|No| incomplete["Incomplete with blocker"]
    passed --> reply["Syseng returns status and all applicable findings to agent"]
    failed --> reply
    incomplete --> reply
    reply --> present["Agent presents draft, examined version, evidence, gaps and actual check result"]
    present --> corrections{"Engineer supplies corrections?"}
    corrections -->|Yes| revise["Agent revises draft"]
    revise --> submit
    corrections -->|No| finish["Review delivery ends"]
```

The evidence bundle is available across the draft reviews for one examination. Each presentation retains the exact submitted contents and its own validation result. The Stage 5.1 traces use supplied examination and check observations. [Workflow](../../model/behaviour/workflows/UC14/UC14_workflow.sysml) · [Examination](../../model/behaviour/workflows/UC14/UC14_examination.sysml) · [Validation](../../model/behaviour/workflows/UC14/UC14_validation.sysml) · [Focused traces](../../tests/model/verificationcontrols/uc14_test.go)
