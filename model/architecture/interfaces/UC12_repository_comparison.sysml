package SysengUC12RepositoryComparison {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::EvidenceScope;
    private import SysengRepositoryEvidenceInterface::RepositoryEvidenceCall;
    private import SysengRepositoryEvidenceInterface::RepositoryEvidenceResult;
    private import SysengUC12Evidence::ImpactRelation;

    item def ReadImpactSnapshot :> RepositoryEvidenceCall {
        doc /* Independent snapshot dependency lookup for enriched UC12. */
        item :>> exchange[1];
    }

    item def ImpactSnapshotObservation :> RepositoryEvidenceResult {
        doc /* The verified snapshot and dependency facts for the impact
               lookup, or named gaps from that same provider operation. */
        item :>> exchange[1];
    }

    item def CompareCompletedImpactChange :> RepositoryEvidenceCall {
        doc /* Independently compare an authorized immutable base and head
               for enriched UC12. The inherited scope is the head. The
               gateway requires both resolved scope identities before dispatch
               and associates this request with both scopes and a fresh
               exchange. The snapshot evidence uses its own exchange. */
        item :>> exchange[1];
        item base : EvidenceScope;
    }

    item def ObservedImpactDelta {
        doc /* Difference independently established by RepositoryAdapter.
               Element additions, modifications and removals identify
               independently observed element changes. Removed relations
               are base facts and introduced relations
               are head facts with resolved endpoints. A replacement
               contributes to both. Empty
               collections in a present delta establish an empty difference. */
        attribute introducedElements : String[*];
        attribute modifiedElements : String[*];
        attribute removedElements : String[*];
        item introducedRelations : ImpactRelation[*];
        item removedRelations : ImpactRelation[*];
    }

    item def CompletedImpactComparison :> RepositoryEvidenceResult {
        doc /* The inherited scope and graph generation are for the head.
               Every response echoes the admitted base, including a response
               that names an evidence gap. A present delta requires verified
               versions and graph generations for both scopes.
               Disputed relation identities identify facts that would rely
               on unresolved evidence. Current snapshot dependencies come
               from their separate exchange. */
        item :>> exchange[1];
        item base : EvidenceScope;
        attribute baseGraphGeneration : String[0..1];
        item delta : ObservedImpactDelta[0..1];
        attribute disputedRelations : String[*];
    }
}
