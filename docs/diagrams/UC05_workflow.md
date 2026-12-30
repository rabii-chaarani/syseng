# UC05 · Generate source code

Stage 5.1, Revision B. One invocation handles the AI agent’s submitted model and requested language. A corrected submission starts at the top with fresh inputs.

```mermaid
flowchart TD
    A["Check model readability and target language"] --> B{"Both usable?"}
    B -->|No| C["Report each unusable input<br/>Return zero files"]
    B -->|Yes| D["Assess behaviour and dependencies for each part<br/>Identify supported files and blocking gaps"]
    D --> E{"Any supported files?"}
    E -->|No| F["Return zero files<br/>Report empty scope or blocking model gaps"]
    E -->|Yes| G["Generate all supported files in the target language<br/>Identify remaining implementation"]
    G --> H{"Any part blocked<br/>even from producing a stub?"}
    H -->|Yes| I["Mark result incomplete<br/>Identify affected parts and unresolved dependencies"]
    H -->|No| J["Deliver files and remaining work"]
    I --> J
```

A supported interface or stub counts as a deliverable. Its remaining implementation is reported even when every part produced files. A gap that blocks every file for one part leaves independently supported outputs deliverable. If all parts are blocked, the zero-file reply includes the affected parts and their unresolved dependencies.

The eight focused traces check the modeled file identities, language, diagnostics and action order. Running generated code against the specified behaviour belongs to completed verification.

[Workflow](../../model/behaviour/workflows/UC05/UC05_workflow.sysml) · [Generation branches](../../model/behaviour/workflows/UC05/UC05_generation.sysml) · [Focused traces](../../tests/model/verificationcontrols/uc05_test.go)
