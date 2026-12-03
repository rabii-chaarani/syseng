package SysengUC09TraceEvidence {
    private import ScalarValues::*;
    private import ControlFunctions::*;

    enum def EndpointKind {
        doc /* Determines which end of a realisation link to match. */
        enum functionEndpoint;
        enum actionEndpoint;
    }
    item def TraceEndpoint {
        doc /* Selection key as submitted and canonical identity within the endpoint kind. */
        attribute selectionKey : String;
        attribute endpointId : String;
        attribute endpointKind : EndpointKind;
        attribute knownOutside : Boolean;
    }
    item def RealisationEvidence {
        doc /* A candidate function/action pair and whether current evidence establishes
               its participation in the realisation of modelled behaviour. */
        attribute functionId : String;
        attribute actionId : String;
        attribute establishedInScope : Boolean;
    }

    item def TraceReply {
        doc /* Observable result for the current selection. */
        attribute counterparts : String[*];
        attribute clarificationFor : String[0..1];
        attribute traceGapFor : String[0..1];
        attribute outsideScopeFor : String[0..1];
    }

    calc def Correspondences {
        doc /* Project the opposite endpoint of each qualifying current-selection link. */
        in ref endpoint : TraceEndpoint;
        in ref candidates : RealisationEvidence[*];
        return attribute counterparts : String[*] =
            if endpoint.endpointKind == EndpointKind::functionEndpoint ?
                candidates->select { in edge : RealisationEvidence;
                    edge.establishedInScope and edge.functionId == endpoint.endpointId
                }->collect { in edge : RealisationEvidence; edge.actionId }
            else candidates->select { in edge : RealisationEvidence;
                    edge.establishedInScope and edge.actionId == endpoint.endpointId
                }->collect { in edge : RealisationEvidence; edge.functionId };
    }
}
