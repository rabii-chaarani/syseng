package SysengUC09TraceSelectionInterface {
    private import ScalarValues::Boolean;
    private import ScalarValues::String;
    private import SysengUC09TraceEvidence::EndpointKind;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengWorkflowContracts::EvidenceScope;

    item def TraceRepositoryGraphSelection {
        doc /* RepositoryAdapter's independent binding of a graph generation
               to the verified repository project and immutable snapshot.
               A pinned receipt carries a nonempty generation. An
               unavailable receipt explicitly marks verified unavailability
               and omits the generation. A missing or empty receipt is
               malformed when this binding was requested. */
        attribute generation : String[0..1];
        attribute unavailable : Boolean[0..1];
    }

    item def TraceEvidenceBinding {
        doc /* Exact UC09 provider selection. The gateway binds these values
               and the authenticated caller to the actual invocation and its
               outstanding EvidenceExchange. The response echoes the values
               after the provider verifies the applicable observed pins. */
        item model : BoundModelSelection;
        item repository : EvidenceScope;
        item graph : TraceRepositoryGraphSelection;
        attribute endpointKind : EndpointKind;
        attribute selectionKey : String;
    }

    item def TraceOutsideScopeProof {
        doc /* Affirmative non-participation of the exact endpoint under the
               applicable pinned trace scope. The owning provider verifies
               the scope relation and names its canonical evidence record.
               Missing or unverified relations supply no proof. */
        attribute endpointId : String;
        attribute scopeEvidenceId : String;
    }

    item def TraceEndpointLookupResult {
        doc /* ModelAdapter establishes model actions in the bound entry and
               RepositoryAdapter establishes functions at the repository
               snapshot and graph generation. IDs are established matches
               of the exact admitted kind and selection. Repeated
               observations of one ID count once. Complete proves all
               matches are present, including a known empty set. A direct
               uniqueness proof names the sole distinct observed ID when
               independently established without enumeration. A supplied
               proof must agree with the sole observed identity, including
               when enumeration is complete. An incomplete result with
               no uniqueness proof supplies no unique endpoint.
               Outside proof is accepted only for the proven unique ID. */
        item pinnedSelection : TraceEvidenceBinding;
        attribute establishedEndpointIds : String[*] ordered nonunique;
        attribute complete : Boolean;
        attribute uniqueEndpointId : String[0..1];
        item outsideScope : TraceOutsideScopeProof[0..1];
    }
}
