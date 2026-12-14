package SysengUC01InitialScheduleOrder {
    private import ScalarValues::*;
    private import SysengUC01Capture::SelectStageOrder;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsEffectKey;
    private import SysengUC01InitialScheduleObservations::FirstNeedsPreflight;
    private import SysengUC01InitialScheduleObservations::ExecuteFirstNeedsCreation;
    private import SysengUC01InitialScheduleCorrelation::*;
    private import SysengUC01InitialScheduleSettlementOrder::SettleFirstNeedsCreation;

    public import SysengUC01InitialScheduleObservations::FirstNeedsOrderObservations;

    action def OrderFirstNeedsSchedule {
        doc /* Within the still-admitted complete interview, reconcile only
               observed typed results. Capture precedes this action. One live
               writer can follow independent first-state selection. */
        in item observed : FirstNeedsOrderObservations;
        in item selection : FirstNeedsPreflight;
        out attribute firstNeedsEligible : Boolean = false;
        out attribute committedVersion : String[0..1];
        out attribute reconciliationRequired : Boolean = false;
        out attribute ordinaryPending : String[0..*] ordered;
        out item originalKey : UC01FirstNeedsEffectKey[0..1];

        first start;
        then decide initializationRoute;
        if MatchesFirstNeedsPreflight(observed, selection) then selectApprovedDefault;
        else done;

        action selectApprovedDefault : SelectStageOrder {
            in attribute :>> projectOrder = ();
        }
        then action compareAndInitialize : ExecuteFirstNeedsCreation {
            in item :>> selection = OrderFirstNeedsSchedule::selection;
            in item :>> proposal = ProposeFirstNeedsSchedule(OrderFirstNeedsSchedule::selection, selectApprovedDefault.effectiveOrder);
        }
        then action settle : SettleFirstNeedsCreation {
            in item :>> selection = OrderFirstNeedsSchedule::selection;
            in item :>> proposal = compareAndInitialize.proposal;
            in item :>> observation = compareAndInitialize.result;
        }
        then action retainResult {
            assign originalKey := settle.originalKey;
            assign committedVersion := settle.committedVersion;
            assign reconciliationRequired := settle.reconciliationRequired;
            assign firstNeedsEligible := settle.firstNeedsEligible;
            assign ordinaryPending := settle.ordinaryPending;
        } then done;
    }

    dependency initialScheduleOrdering from OrderFirstNeedsSchedule
        to SysengUC01Capture::CaptureNeeds,
           SysengUC01GovernedDraftObservations::ReadGovernedDraftPreparation;
}
