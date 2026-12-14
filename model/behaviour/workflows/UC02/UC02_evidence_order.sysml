package SysengUC02EvidenceOrder {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02Observations::*;
    private import SysengUC02Attempt::PlanningRevision;

    enum def RevisionDisposition {
        doc /* A domain result requires authoritative evidence for the requested pin. */
        enum ready;
        enum unavailable;
        enum aborted;
    }

    enum def RulesDisposition {
        doc /* Keep provider failure distinct from confirmed configuration outcomes. */
        enum ready;
        enum emptyConfiguration;
        enum blockedResolution;
        enum aborted;
    }

    enum def PlanningOrderDisposition {
        doc /* The next approved domain action, or an operation failure before it. */
        enum operationError;
        enum refuse;
        enum closeUnavailableRevision;
        enum reportUnresolvedSelections;
        enum recommendRules;
        enum reportRuleBlocker;
        enum inspectAndBuild;
        enum saveRetainedCandidate;
    }

    calc def PlanningDispositionForRules {
        doc /* Carry a rule judgment to its corresponding next planning action. */
        in attribute observed : RulesDisposition;
        return attribute destination : PlanningOrderDisposition =
            if observed == RulesDisposition::ready ? PlanningOrderDisposition::inspectAndBuild else
            if observed == RulesDisposition::emptyConfiguration ? PlanningOrderDisposition::recommendRules else
            if observed == RulesDisposition::blockedResolution ? PlanningOrderDisposition::reportRuleBlocker
            else PlanningOrderDisposition::operationError;
    }

    action def AcquirePlanningRevisionEvidence {
        doc /* Establish the requested revision before selection evaluation.
               An open request uses its previously bound immutable pin. */
        in attribute requestedKey : String;
        in attribute retainedPin : String[0..1];
        in item observation : PlanningRevisionObservation[0..1];
        out attribute revisionDisposition : RevisionDisposition = RevisionDisposition::aborted;
        out item revision : PlanningRevision[0..1];
        out attribute pin : String[0..1];
        first start;
        then action verifyRevisionObservation {
            out attribute matches : Boolean =
                if observation->isEmpty() ? false else
                observation.boundToAdmittedCall and observation.status == AcquisitionStatus::established and
                observation.requestedKey == requestedKey and
                (retainedPin->isEmpty() or observation.pinnedKey == retainedPin);
        }
        then revisionEvidence;
        decide revisionEvidence;
        if verifyRevisionObservation.matches then classifyRevision;
        else done;
        action classifyRevision {
            assign revisionDisposition := if observation.revision->isEmpty() ? RevisionDisposition::unavailable else
                if observation.pinnedKey->notEmpty() and observation.pinnedKey != "" and observation.revision.revisionKey == requestedKey ?
                    RevisionDisposition::ready else RevisionDisposition::aborted;
            assign revision := if revisionDisposition == RevisionDisposition::ready ? observation.revision else ();
            assign pin := if revisionDisposition == RevisionDisposition::ready ? observation.pinnedKey else ();
        }
        then done;
    }
}
