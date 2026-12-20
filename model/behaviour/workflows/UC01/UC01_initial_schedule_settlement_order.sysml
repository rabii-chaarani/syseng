package SysengUC01InitialScheduleSettlementOrder {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01InitialScheduleEffect::*;
    private import SysengUC01InitialScheduleObservations::*;
    private import SysengUC01InitialScheduleCorrelation::*;
    private import SysengUC01InitialScheduleSettlement::*;
    private import SysengUC01InitialScheduleCurrent::ReadCurrentFirstNeedsSchedule;

    action def SettleFirstNeedsCreation {
        doc /* Classify one fenced writer observation. Only an independently
               confirmed original commit can proceed to exact current
               readback. This action never invokes the writer. */
        in item selection : FirstNeedsPreflight;
        in item proposal : UC01FirstNeedsProposal;
        in item observation : FirstNeedsWriterObservation[0..1];
        out attribute firstNeedsEligible : Boolean = false;
        out attribute committedVersion : String[0..1];
        out attribute reconciliationRequired : Boolean = false;
        out attribute ordinaryPending : String[0..*] ordered;
        out item originalKey : UC01FirstNeedsEffectKey[0..1];

        first start;
        then action retainOriginal {
            if MatchesFirstNeedsAttempt(proposal, observation) and not observation.suppressedBeforeForwarding and
                MatchesFirstNeedsOriginal(selection, proposal, observation.originalKey) {
                assign originalKey := observation.originalKey;
            }
        }
        then decide receiptRoute;
        if MatchesFirstNeedsAttempt(proposal, observation) and observation.suppressedBeforeForwarding and
            observation.originalKey->isEmpty() and observation.settlement->isEmpty() then done;
        if originalKey->notEmpty() and IsFirstNeedsCommitted(originalKey, observation.settlement) then confirmOriginal;
        if originalKey->notEmpty() and IsFirstNeedsNoCommit(originalKey, observation.settlement) then done;
        else markUnknown;

        action markUnknown { assign reconciliationRequired := true; } then done;

        action confirmOriginal {
            assign committedVersion := observation.settlement.committedDesignVersion;
        }
        then action readCommittedSchedule : ReadCurrentFirstNeedsSchedule {
            in item :>> retainedKey = originalKey;
            in item :>> committed = observation.settlement;
            in item :>> interview = selection.interview.exchange;
        }
        then action retainReadback {
            assign ordinaryPending := readCommittedSchedule.ordinaryPending;
            assign firstNeedsEligible := readCommittedSchedule.eligible;
        } then done;
    }
}
