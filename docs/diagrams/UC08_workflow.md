# UC08 · Exercise an existing model scenario

Stage 5.1, revision A. Each request selects one model and scenario and supplies its inputs. The exercise runs independently of design or change approval.

```mermaid
flowchart TD
    A([Engineer submits a standalone exercise]) --> B{Read selected model}
    B -->|Unreadable| B1[Report the model read blocker]
    B -->|Readable| C{Resolve selected scenario}
    C -->|Unresolved| C1[Report the selection blocker]
    C -->|Resolved| D{Check needed inputs}
    D -->|Missing| D1[Identify the missing input]
    D -->|Available| E{Check behaviour needed to start}
    E -->|Missing| E1[Identify the missing start behaviour]
    E -->|Available| F[Run resolved scenario with supplied inputs<br/>Record model-defined observations as they occur]
    F -->|Completed| G([Return this run's observed action order,<br/>state changes and outputs])
    F -->|Stopped early| H([Report actual cause and return all observations<br/>available from this run up to the stop])
    B1 --> I([End before scenario starts])
    C1 --> I
    D1 --> I
    E1 --> I
```

Missing behaviour reached during execution takes the early-stop path. The reply preserves repeated actions in order. If execution stops before the first observation, the engineer receives the cause and an empty observation record.

[Workflow model](../../model/behaviour/workflows/UC08/UC08_workflow.sysml) · [Focused execution traces](../../tests/model/verificationcontrols/uc08_test.go)
