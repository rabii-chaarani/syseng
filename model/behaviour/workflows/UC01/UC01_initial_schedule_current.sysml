package SysengUC01InitialScheduleCurrent {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsEffectKey;
    private import SysengUC01InitialScheduleReadback::UC01FirstNeedsSettlement;
    private import SysengUC01InitialScheduleObservations::ObserveCommittedFirstNeeds;
    private import SysengUC01InitialScheduleSettlement::MatchesFirstNeedsReadback;

    action def ReadCurrentFirstNeedsSchedule {
        doc /* Project ordinary Needs work only from typed, current readback
               for the independently corroborated original settlement. */
        in item retainedKey : UC01FirstNeedsEffectKey;
        in item committed : UC01FirstNeedsSettlement;
        in item interview : EvidenceExchange;
        out attribute eligible : Boolean = false;
        out attribute ordinaryPending : String[0..*] ordered;

        first start;
        then action read : ObserveCommittedFirstNeeds {
            in item :>> key = retainedKey;
        }
        then decide readbackRoute;
        if MatchesFirstNeedsReadback(retainedKey, committed, interview, read.read, read.observed) then exposeFirstNeeds;
        else done;

        action exposeFirstNeeds {
            assign ordinaryPending := read.observed.current.schedule.pendingStages;
            assign eligible := true;
        } then done;
    }
}
