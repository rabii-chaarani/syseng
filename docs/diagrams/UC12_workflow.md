# UC12 workflow order · Revision A

Each invocation assesses one proposed or completed change against the repository state submitted with it.

```mermaid
flowchart TD
    request["Agent submits change and repository state"]
    bind["Bind the submitted evidence<br/>Apply dependency additions, removals and replacements"]
    resolve["Resolve each change target<br/>Record any unresolved target"]
    direct["Identify directly affected code elements and behaviours"]
    trace["Follow supported dependencies from direct effects<br/>Keep one path per downstream effect and record reachable gaps"]
    route{"Any unresolved target<br/>or reachable dependency gap?"}
    partial["Partial report<br/>Name the gaps and retain every established impact and path"]
    complete["Complete report<br/>Return direct effects and downstream effects with paths"]
    reply["Deliver report to agent"]
    request --> bind --> resolve --> direct --> trace --> route
    route -->|Yes| partial --> reply
    route -->|No| complete --> reply
    reply -.->|Agent submits clarification as a new request| request
```

An empty report is complete when the evidence establishes no impacts. If the change cannot be resolved, the reply identifies the missing target and marks the assessment incomplete even when it establishes no impact. A missing dependency leaves independently supported paths available.

The normalized change identifies endpoints directly affected by an evidenced removal. Subsequent downstream paths follow the relations supported after applying the submitted changes.

[SysML workflow](../../model/behaviour/workflows/UC12/UC12_workflow.sysml) · [Focused execution traces](../../tests/model/check_uc12_workflow.py)
