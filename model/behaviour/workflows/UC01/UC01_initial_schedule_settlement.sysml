package SysengUC01InitialScheduleSettlement {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsEffectKey;
    private import SysengUC01InitialScheduleReadback::*;
    private import SysengUC01InitialScheduleCorrelation::*;

    calc def IsFirstNeedsCommitted {
        doc /* Confirm original settlement and nonempty committed version. */
        in item key : UC01FirstNeedsEffectKey;
        in item reported : UC01FirstNeedsSettlement[0..1];
        return attribute confirmed : Boolean = reported->notEmpty() and
            SameFirstNeedsKey(key, reported.key) and reported.outcome == UC01FirstNeedsSettlementKind::committed and
            reported.committedDesignVersion->notEmpty() and reported.committedDesignVersion != "";
    }

    calc def IsFirstNeedsNoCommit {
        doc /* Only affirmative authoritative noncommit is terminal. */
        in item key : UC01FirstNeedsEffectKey;
        in item reported : UC01FirstNeedsSettlement[0..1];
        return attribute confirmed : Boolean = reported->notEmpty() and
            SameFirstNeedsKey(key, reported.key) and reported.outcome == UC01FirstNeedsSettlementKind::noCommit and
            reported.committedDesignVersion->isEmpty();
    }

    calc def MatchesFirstNeedsReadback {
        doc /* Verify fresh read and original settlement independently of the
               Gate permit. The exact current item affirms predecessor absence. */
        in item key : UC01FirstNeedsEffectKey;
        in item original : UC01FirstNeedsSettlement;
        in item interview : EvidenceExchange;
        in item read : UC01FirstNeedsRead[0..1];
        in item observed : UC01FirstNeedsReadback[0..1];
        return attribute current : Boolean = read->notEmpty() and observed->notEmpty() and
            read.exchange.invocationId == key.exchange.invocationId and
            read.exchange.requestId != "" and read.exchange.requestId != key.exchange.requestId and
            read.exchange.requestId != interview.requestId and
            SameFirstNeedsExchange(read.exchange, observed.query.exchange) and
            SameFirstNeedsKey(key, read.key) and SameFirstNeedsKey(key, observed.query.key) and
            IsFirstNeedsCommitted(key, observed.original) and
            original.committedDesignVersion == observed.original.committedDesignVersion and
            observed.current->notEmpty() and SameFirstNeedsKey(key, observed.current.key) and
            SameFirstNeedsBase(key.base, observed.current.base) and
            SameFirstNeedsSchedule(key.schedule, observed.current.schedule) and
            observed.current.designVersion == original.committedDesignVersion and
            observed.current.schedule.pendingStages->notEmpty() and observed.current.schedule.pendingStages#(1) == "Needs";
    }
}
