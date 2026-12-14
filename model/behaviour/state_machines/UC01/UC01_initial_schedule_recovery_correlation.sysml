package SysengUC01InitialScheduleRecoveryCorrelation {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsEffectKey;
    private import SysengUC01InitialScheduleReadback::*;
    private import SysengUC01InitialScheduleCorrelation::*;
    private import SysengUC01InitialScheduleSettlement::*;
    private import SysengUC01InitialScheduleRecoveryObservations::*;

    calc def MatchesFirstNeedsRecoveryReceiver {
        doc /* Before opening a provider read, match the owning occurrence
               and its already retained exact private reference. */
        in item request : RecheckFirstNeedsSettlement;
        in item owner : AuthenticatedCaller;
        in attribute reference : String[0..1];
        return attribute matches : Boolean = reference->notEmpty() and reference != "" and
            request.originalEffectReference == reference and SameFirstNeedsCaller(request.caller, owner);
    }

    calc def MatchesFirstNeedsRecoveryRead {
        doc /* A newly authorized invocation reads the exact original held
               effect. A current peer's identity proves no writer authority. */
        in item request : RecheckFirstNeedsSettlement;
        in item retained : UC01FirstNeedsEffectKey[0..1];
        in item resolved : UC01FirstNeedsEffectKey[0..1];
        in item expected : UC01FirstNeedsRead[0..1];
        in item observed : UC01FirstNeedsReadback[0..1];
        return attribute matches : Boolean = resolved->notEmpty() and
            expected->notEmpty() and observed->notEmpty() and
            resolved.effectId == request.originalEffectReference and
            SameFirstNeedsCaller(request.caller, resolved.caller) and
            (retained->isEmpty() or SameFirstNeedsKey(retained, resolved)) and
            request.exchange.invocationId != "" and request.exchange.invocationId != resolved.exchange.invocationId and
            request.exchange.requestId != "" and
            SameFirstNeedsExchange(request.exchange, expected.exchange) and
            SameFirstNeedsExchange(expected.exchange, observed.query.exchange) and
            SameFirstNeedsKey(resolved, expected.key) and SameFirstNeedsKey(resolved, observed.query.key);
    }

    calc def FirstNeedsRecoveredStatus {
        doc /* A valid historical result independently confirms settlement.
               Eligibility also needs current matching version, stage and
               base from that same read. */
        in item resolved : UC01FirstNeedsEffectKey;
        in item observed : UC01FirstNeedsReadback;
        in attribute confirmedVersion : String[0..1];
        return attribute status : FirstNeedsRecoveryStatus =
            if IsFirstNeedsCommitted(resolved, observed.original) ?
                (if confirmedVersion->notEmpty() and confirmedVersion != observed.original.committedDesignVersion ?
                    FirstNeedsRecoveryStatus::unresolved else
                (if observed.current->notEmpty() and SameFirstNeedsKey(resolved, observed.current.key) and
                    SameFirstNeedsBase(resolved.base, observed.current.base) and
                    SameFirstNeedsSchedule(resolved.schedule, observed.current.schedule) and
                    observed.current.designVersion == observed.original.committedDesignVersion and
                    observed.current.schedule.pendingStages->notEmpty() and observed.current.schedule.pendingStages#(1) == "Needs" ?
                    FirstNeedsRecoveryStatus::current else FirstNeedsRecoveryStatus::committed))
            else if IsFirstNeedsNoCommit(resolved, observed.original) and observed.current->isEmpty() ?
                FirstNeedsRecoveryStatus::noCommit
            else FirstNeedsRecoveryStatus::unresolved;
    }
}
