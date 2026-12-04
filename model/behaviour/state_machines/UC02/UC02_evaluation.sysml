package SysengUC02Evaluation {
    private import SequenceFunctions::*;
    private import SysengUC02Dispatch::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Workflow::GenerateImplementationPlanWorkflow;

    abstract state def PlanningCallEvaluation {
        doc /* Dispatch one call at a time. Entry runs the approved workflow once
               and records its caller-specific reply before any completion guard runs. */
        ref item currentCall : DispatchedCall[0..1];
        ref item latestReply : PlanningCallResult[0..1];
        ref item lastAccepted : PlanningCallResult[0..1] = ();

        entry; then awaitingSubmission;
        state awaitingSubmission;
        state evaluating {
            entry action evaluate {
                first start;
                then action run : GenerateImplementationPlanWorkflow {
                    in item :>> planningInput = currentCall;
                    in attribute :>> callerId = currentCall.callerId;
                    in item :>> observationSet = AttemptForCall(currentCall.observations, lastAccepted);
                }
                then action remember {
                    assign latestReply := run.result;
                    if run.result.record->notEmpty() { assign lastAccepted := run.result; }
                }
                then done;
            }
        }
        transition startRequest first awaitingSubmission accept submission : StartPlanning
            do action { assign currentCall := submission; } then evaluating;
        transition unknownRequest first awaitingSubmission accept followUp : ContinuePlanning
            do action { assign currentCall := followUp; } then evaluating;
    }

}
