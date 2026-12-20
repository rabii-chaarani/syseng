package SysengUC01InitialScheduleEvaluation {
    private import SequenceFunctions::*;
    private import SysengUC01InitialScheduleOrder::OrderFirstNeedsSchedule;
    private import SysengUC01InitialScheduleObservations::FirstNeedsSelectionDecision;
    private import SysengUC01InitialScheduleCorrelation::MatchesFirstNeedsPreflight;
    private import SysengUC01InitialScheduleProjection::FirstNeedsScheduleProjection;

    abstract state def FirstNeedsScheduleEvaluation :> FirstNeedsScheduleProjection {
        doc /* A matching actual fresh observation enables one evaluation.
               The live writer independently rechecks the exact effect. */

        state evaluating {
            entry action evaluate {
                first start;
                then action run : OrderFirstNeedsSchedule {
                    in item :>> observed = request.interview;
                    in item :>> selection = preflight;
                }
                then action retainOrder {
                    assign eligible := run.firstNeedsEligible;
                    assign commitConfirmed := run.committedVersion->notEmpty();
                    assign confirmedVersion := run.committedVersion;
                    assign unknownSettlement := run.reconciliationRequired;
                    assign retainedKey := run.originalKey;
                    assign originalEffectReference := preflight.effectId;
                }
                then done;
            }
        }

        transition evaluateFresh first selected
            if selectedDisposition == FirstNeedsSelectionDecision::fresh and originalEffectReference->isEmpty() and
               MatchesFirstNeedsPreflight(request.interview, preflight)
            then evaluating;
    }
}
