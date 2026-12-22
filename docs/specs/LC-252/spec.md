# LC-252 · Standalone interface audit

Revision 1 · Syseng verification · [LC-252](https://linear.app/loopconnect/issue/LC-252) under [LC-235](https://linear.app/loopconnect/issue/LC-235).
Approval and status are tracked in [the decision record](approval.md).

## Scope and execution brief

The coordinator owns this change on dev 3440826ae03ae3736ef097208d3ff3b7c4bfbb72,
model tree 8449cd51069760ea2e65d0df2ea4ca1106f16eed.
Linear's planning snapshot 75f1db54 has since acquired UC01 review and
UC12 evidence changes. Use the complete current model. Preserve its
requirements, verification cases, approved port declarations and all 23
system and broker links.

The shared exporter stops after 30 seconds, before standalone OpenSysML
0.13.0 can resolve this checkout. The checker also excludes the private
connection inside [ModelAdapter](../../../model/architecture/subsystems/project_services.sysml).
Use the [native contract](../../../model/architecture/interfaces/UC08_native_execution.sysml)
and [deployment](../../../model/architecture/desktop_deployment.sysml) for its
endpoints. The check supports R-UC08-01 and VC-UC08-01. It establishes
structural prerequisites only. The [native evidence matrix](../../stage-8-qualification.md)
still requires independent execution.

| ID | Observable requirement | Owner and verification |
| --- | --- | --- |
| A1 | A full, cold export finishes within a finite deadline. A failed, expired, missing, malformed or empty export cannot reuse a stale result. | tests/model/check_model.py · real CLI and failed-export controls |
| A2 | Check all 24 distinct modeled connections. Require the private nativeScenario to scenarioExecution.execute route, its owner, named port contract and correct direction. Reject missing, duplicate, exposed or misdirected links. | tests/model/check_interface_contracts.py · full export and mutated copies |
| A3 | Existing caller restrictions, provider exchanges, fixtures and document queries remain enforced. | Run the standalone interface checker and both README queries on the same revision. |

The only other writable paths are tests/model/test_interface_audit.py and
this directory's spec.md, approval.md and evidence.md. Record Red before
checker edits and Green on the same controls. Attach executed results to
LC-252. Independent review and a PR to dev are the handoff.

No new permissions, persistent state, runtime flags, generated behavior or
dependencies. Export into the caller's disposable directory. On failure
return an error and retry with a fresh export. Revert the checker patch
to restore the prior behavior. No change to MCI or production provenance
checks. LC-237 remains subject to LC-160, model reconciliation and full
production binding evidence. This slice grants no release or rollout.
