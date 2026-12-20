package SysengUC10Resolution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC10Attempt::*;
    private import SysengUC10Evidence::*;

    action def ResolveSelection {
        doc /* Select the resolver evidence for exactly this behaviour and case. */
        in attribute behaviour : String;
        in attribute caseId : String;
        in item resolutions : ResolutionEvidence[1..*];
        out item selected : ResolutionEvidence[0..1];
        out item failure : VerificationReply[0..1];
        ref matches : ResolutionEvidence[*];
        first start;
        then action resolve { assign matches := resolutions->select { in candidate : ResolutionEvidence;
            candidate.behaviour == behaviour and candidate.caseId == caseId }; }
        then decide countRoute;
        if matches->size() != 1 then reportUnresolved;
        else inspectTarget;
        action reportUnresolved { assign failure := InconclusiveReply(
            "selection does not resolve uniquely", matches.observations); }
        then done;
        action inspectTarget;
        then decide availability;
        if matches.target->isEmpty() then reportMissing;
        else acceptTarget;
        action reportMissing { assign failure := InconclusiveReply(matches.cause, matches.observations); }
        then done;
        action acceptTarget { assign selected := matches; }
        then done;
    }
}
