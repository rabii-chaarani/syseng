# UC15 · Enforce required tools and workflow

Stage 5.1, revision B. Read the first diagram once per attempt. A pass leads into the second diagram once per proposed effect, including each part of a multipart operation.

```mermaid
flowchart TD
    A(["New attempt or retry · read or write, any route"]) --> ID["Identify attempt and read current conditions"]
    ID --> W{"Applicable approved workflow known?"}
    W -->|No| MW["Report unresolved workflow"]
    W -->|Yes| T{"Required tool available?"}
    T -->|No| MT["Name unavailable tool"]
    T -->|Yes| R{"Actual route uses required tool?"}
    R -->|No| RT["Report wrong route and name required tool"]
    R -->|Yes| S{"Current step permits operation?"}
    S -->|No| RS["Report forbidden step and name required step"]
    MW & MT & RT & RS --> B(["Reply to this attempt · zero effects"])
    S -->|Yes| P(["Issue pass for this attempt · assess proposed effects below"])
```

```mermaid
flowchart TD
    P(["Attempt passed"]) --> N{"Next proposed effect?"}
    N -->|No| E(["Finish with ordered effect outcomes"])
    N -->|Yes| C{"Does the pass still apply at this effect?"}
    C -->|No| X["Suppress effect · stale pass"]
    C -->|Yes| I{"Independent rules permit effect?"}
    I -->|No| D["Suppress effect · independent denial"]
    I -->|Yes| Y["Produce result or project change"]
    X & D & Y --> O["Record this outcome after earlier outcomes"]
    O --> N
```

The effect check matches the attempt, operation, workflow, governing step, route and required tool. It also checks current tool availability and step permission. A later retry starts at the top with its own identity and reply, even if its inputs or blocker match an earlier attempt.

[Workflow](../../model/behaviour/workflows/UC15/UC15_workflow.sysml) · [Effect check](../../model/behaviour/workflows/UC15/UC15_effect.sysml) · [Focused traces](../../tests/model/check_uc15_workflow.py)
