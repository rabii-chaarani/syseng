# Review, execution and code evidence

The broker owns `SYSENG_ENABLE_REVIEW_EVIDENCE`. Only the value `1` enables
the new registrations. Leave it unset for normal installations. Remove the
flag after provider qualification and rollout approval. Retire active
sessions when changing a host profile. The switch grants no execution,
repository, policy or publication authority.

## Engineer operations

Use `NewDesignReviewHandler` and `NewTraceHandler` on the protected engineer
workflow channel. Supply the trusted ModelAdapter and, for trace, a
RepositoryAdapter configured with `RunWithTraceResolver`. Resolution is
separate from observation. The scope resolver maps a key to an immutable
snapshot. The graph resolver returns the snapshot it actually observed and
its generation. An empty generation reports unavailable evidence for that
snapshot. A different snapshot blocks the request.

A review presents material and gaps without recording an approval.
Review expectations use the metadata in
[UC07](../model/architecture/interfaces/UC07_review_evidence.sysml).
Directed dependency and positive satisfaction links must have identified
design and criterion endpoints. Tracing resolves the selected action or
function before following links. Reverse tracing checks candidate action
identities against the selected model.

Existing UC06 investigation, UC08 scenario admission and UC10 registered
checks keep their own protected handlers and opt-ins. Preparation does not
start a scenario. The private provider consumes the prepared binding once.
A registered check uses the observed build, termination and case evidence
when deciding a verdict. The review switch cannot turn either runner on.

## Agent operations

Register `CatalogEndpoint.EvidenceDispatcher` with a trusted immutable
project and snapshot, a repository observer and the existing authority
and records services. The catalog authenticates each attempt and fences
the computation and publication separately. Provide isolated records
lanes backed by the same protected database across examination and
validation calls. The validation model entry must belong to the same
pinned snapshot. Unmatched examination IDs require clarification.
Duplicate drafts retain separate ordered receipts.

| Operation | Evidence |
| --- | --- |
| Select tests | Separate update and run links, with independent gaps |
| Assess impact | Repository elements, dependencies and a trusted typed change receipt |
| Locate edit targets | Qualified symbols, locations and reasons before any later source read |
| Examine codebase | Scoped implementation and test citations and explicit gaps |
| Validate drafts | Retained caller, project and examination plus exact submitted contents |

The public UC12 operation remains `syseng_assess_impact`. Its free-text
description cannot establish dependency changes. A configured
`ImpactDeltaProvider` supplies proposed facts or completed comparison
evidence bound to the exchange, snapshot and generation. Without a
qualified delta, the reply retains supported impacts and identifies
the gap in `unresolvedRelations`. The separately modeled enriched
operation has no public Go binding in this baseline.

## Verification and limits

Run `go test -count=1 ./...` with Go 1.27.4 and standalone OpenSysML 0.13.0.
The Milestone 5 macOS job builds the repository's private UC08 provider
from pinned source and checks its digest before the tagged native tests.
Controlled repository fixtures exercise the provider contracts. Live graph
indexing, installed host qualification and release remain separate.
No generated executable behavior is added.
