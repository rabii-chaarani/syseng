# UC09 workflow order · revision A

One invocation traces the engineer’s submitted selection against its current evidence.

```mermaid
flowchart TD
    A["Resolve the submitted function or model action"] --> B{"Exactly one matching endpoint?"}
    B -->|No| C["Identify the submitted selection for clarification"]
    B -->|Yes| D["Find established realisation links for this endpoint"]
    D --> E{"Any qualifying links?"}
    E -->|Yes| F["Return all corresponding model actions for a function,<br/>or all corresponding functions for a model action"]
    E -->|No| G{"Evidence establishes the item is outside scope?"}
    G -->|Yes| H["Report the trace gap and identify the item as outside scope"]
    G -->|No| I["Report the trace gap for the selected item"]
```

Each leaf is the reply for this invocation. An in-scope item with no links and an item of unknown scope both reach the plain gap reply. The scope decision determines a field in that reply. The engineer receives one response.

[Selection workflow](../../model/behaviour/workflows/UC09/UC09_workflow.sysml) · [Resolved trace assessment](../../model/behaviour/workflows/UC09/UC09_resolved_trace.sysml) · [Focused execution traces](../../tests/model/verificationcontrols/uc09_workflow_test.go)
