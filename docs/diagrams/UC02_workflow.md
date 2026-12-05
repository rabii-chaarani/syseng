# UC02 · Generate an implementation plan

The engineer approved the revised Stage 5.1 workflow order on 5 December 2026. Each reply goes only to the caller. Dashed arrows represent a later call by the original caller using the same open request ID and pinned revision.

```mermaid
flowchart TD
    N(["Agent or engineer submits scenarios and revision"]) --> A["Assign a new request ID"]
    A --> V{"Revision available?"}
    V -->|No| VR["Report unavailable revision"]
    V -->|Yes| S{"All selections resolved?"}
    S -->|No| U["Return ID and unresolved selections<br/>Keep valid selections and request open"]
    U -.->|Correct outstanding selections| S
    S -->|Yes| R{"Current engineer rules"}
    R -->|None configured| M["Return ID and recommend configuration<br/>Keep request open"]
    R -->|Resolution blocked| B["Return ID and rule blocker<br/>Keep request open"]
    M -.->|Retry after configuration| R
    B -.->|Retry after repair| R
    R -->|All resolved| P["Collect selected scenarios and transitive prerequisites<br/>Include shared interfaces"]
    P --> G{"Can every task be ordered<br/>and given an observable outcome?"}
    G -->|No| GAP["Return ID and blocking gaps"]
    VR --> X(["Close without a plan"])
    GAP --> X
    G -->|Yes| T["Generate candidate in prerequisite order<br/>Use stable tie-breaks and flag missing references"]
    T --> W["Save completed request and candidate under the ID"]
    W --> D{"Save succeeded?"}
    D -->|No| F["Return ID and save blocker<br/>Keep request open and retain candidate"]
    F -.->|Retry the same candidate| W
    D -->|Yes| OK["Return exact saved plan and ID"]
    OK --> Z(["Close request"])
```

A follow-up with a closed, unknown, or mismatched ID, or from a different caller, receives a refusal and preserves the existing record. Planning after closure starts with a new request.

[SysML workflow](../../model/behaviour/workflows/UC02/UC02_workflow.sysml) · [Requirement traces](../../model/behaviour/workflows/UC02/UC02_traces.sysml)
