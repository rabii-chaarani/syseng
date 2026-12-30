# UC10 verification attempt lifecycle

**Stage 5.2, revision A · Approved on 30 November 2026.** One instance owns one invocation. Creation binds the engineer’s selected behaviour and case and that attempt’s resolver and runner inputs. A second invocation, including a retry, creates a separate instance.

```mermaid
stateDiagram-v2
    state "Verifying" as verifying
    state "Passed" as passed
    state "Failed" as failed
    state "Inconclusive" as inconclusive
    [*] --> verifying : Attempt created with inputs
    verifying : do / Run approved UC10 workflow once and retain its full reply
    verifying --> passed : Completed with retained passed verdict
    verifying --> failed : Completed with retained failed verdict
    verifying --> inconclusive : Completed with retained inconclusive verdict
```

| Terminal state | Observable result |
|---|---|
| Passed | The selected case criteria establish a pass. The retained reply contains this execution’s observations, the case model revision and the actual tested build. |
| Failed | The criteria establish failure. The reply carries the same execution-specific provenance. An early stop can yield either conclusive verdict. |
| Inconclusive | A resolution or launch refusal, unknown or different tested build, or insufficient observations yields the cause and all available observations from this attempt. A refusal before launch produces zero starts. |

The workflow’s completion and a present reply enable a terminal transition. The three verdict guards are mutually exclusive. Each terminal state has no outgoing transition or additional publication action. While the runner is unfinished the instance remains in Verifying. The approved workflow specifies no deadline.

The focused test exercises early pass and fail, loss before launch, missing links, unknown and mismatched builds, normal and early insufficient evidence, and a normal pass. It checks two reads of each complete reply, then schedules nine independent attempts together in declared and reverse order. All nine enter Verifying before the first terminal transition. The traces compare action order, retained reply identity and the final state of each instance. These simulations use controlled boundary evidence.

[State machine](../../model/behaviour/state_machines/UC10_lifecycle.sysml) · [Approved workflow](UC10_workflow.md) · [Lifecycle traces](../../tests/model/verificationcontrols/uc10_lifecycle_test.go) · [Verification cases](../../model/verification/UC10_verification.sysml)
