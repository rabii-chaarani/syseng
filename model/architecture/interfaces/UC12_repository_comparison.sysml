package SysengUC12RepositoryComparison {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::EvidenceScope;
    private import SysengUC12Evidence::ImpactRelation;

    abstract item def ImpactRepositoryRequest {
        doc /* Selects an enriched UC12 operation on the Repository Evidence Port. */
    }

    abstract item def ImpactRepositoryReply {
        doc /* Identifies the enriched UC12 operation that produced the result. */
    }

    item def ReadImpactSnapshot :> ImpactRepositoryRequest {
        doc /* Independent snapshot dependency lookup for enriched UC12. */
    }

    item def ImpactSnapshotObservation :> ImpactRepositoryReply {
        doc /* The verified snapshot and dependency facts for the impact
               lookup, or named gaps, are carried by the outer result. */
    }

    item def CompareCompletedImpactChange :> ImpactRepositoryRequest {
        doc /* Independently compare an authorized immutable base and head
               for enriched UC12. The outer call's scope is the head. The
               gateway requires both resolved scope identities before dispatch
               and associates this request with both scopes and a fresh
               exchange. The snapshot evidence uses its own exchange. */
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

    item def CompletedImpactComparison :> ImpactRepositoryReply {
        doc /* The outer result's scope and graph generation are for the head.
               Every response echoes the admitted base, including a response
               that names an evidence gap. A present delta requires verified
               versions and graph generations for both scopes.
               Disputed relation identities identify facts that would rely
               on unresolved evidence. Current snapshot dependencies come
               from their separate exchange. */
        item base : EvidenceScope;
        attribute baseGraphGeneration : String[0..1];
        item delta : ObservedImpactDelta[0..1];
        attribute disputedRelations : String[*];
    }
}
