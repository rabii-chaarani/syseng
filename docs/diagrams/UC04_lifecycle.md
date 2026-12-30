# UC04 · Repository scaffold invocation

Stage 5.2 revision A. Each agent submission creates one invocation with its own bound model. The two terminal states retain the agent's reply.

```mermaid
stateDiagram-v2
    [*] --> executing : Create instance with bound submission
    executing : Run approved workflow once
    executing : Retain its scaffold and blocker outputs
    executing --> scaffoldReturned : Scaffold present and blocker absent
    executing --> generationBlocked : Scaffold absent and blocker present
```

Guards run after the workflow completes and its reply is retained. A scaffold with zero directories reaches `scaffoldReturned`. If both diagnostics are supplied, the workflow returns the read diagnostic before attempting layout and the lifecycle reaches `generationBlocked`. A corrected submission starts a new instance, leaving the earlier reply available on its original instance.

[Lifecycle model](../../model/behaviour/state_machines/UC04_lifecycle.sysml) · [Approved workflow diagram](UC04_workflow.md) · [Focused lifecycle traces](../../tests/model/verificationcontrols/uc04_lifecycle_test.go)
