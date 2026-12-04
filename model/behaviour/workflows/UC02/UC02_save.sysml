package SysengUC02Save {
    private import ScalarValues::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::*;
    private import SysengPlanningTypes::*;

    action def SaveAndReturn {
        doc /* Save the retained candidate, reply to this caller, then close on success. */
        in item receipt : PlanningCallResult;
        in item attempt : PlanningAttempt;
        in item candidate : ImplementationPlan;
        action saveCandidate {
            doc /* Retrieve the retained candidate for this ID and attempt to save
                   it and the completed request together. A retry uses the same
                   candidate and original resolved inputs. */
            in item activeRecord : RequestEvidence = receipt.record;
            in item toSave : ImplementationPlan = candidate;
            in item completedRecord : RequestEvidence = new RequestEvidence(
                requestId = activeRecord.requestId, callerId = activeRecord.callerId,
                modelRevision = activeRecord.modelRevision, scenarioSelections = activeRecord.scenarioSelections,
                unresolvedSelections = (), rulesUsed = activeRecord.rulesUsed, plan = toSave, closed = true);
            out attribute saved : Boolean = attempt.saveSucceeded;
            out attribute saveBlocker : String[0..1] default = attempt.saveBlocker;
            out item savedRequest : RequestEvidence[0..1] = if saved ? completedRecord else ();
        }
        action replySaveBlocker {
            doc /* Withhold the plan, report the blocker and ID, and retain the
                   open request and candidate for another save attempt. */
            assign receipt.outcome := "saveBlocker";
            assign receipt.details := saveCandidate.saveBlocker;
            assign receipt.pending := CallRoute::saveRetry;
            assign receipt.record.plan := candidate;
        }
        action returnSavedPlan {
            in item plan : ImplementationPlan[0..1] = saveCandidate.savedRequest.plan;
            doc /* Return the exact saved plan and current ID. */
            assign receipt.outcome := "plan";
            assign receipt.returnedPlan := plan;
            assign receipt.record.plan := plan;
        }
        action closeRequest {
            doc /* Close this ID. Further planning requires a new request. */
            assign receipt.record.closed := true;
        }
        first start then saveCandidate;
        succession first saveCandidate then saveRoute;
        decide saveRoute;
        if saveCandidate.saved then returnSavedPlan;
        else replySaveBlocker;
        succession first replySaveBlocker then done;
        succession first returnSavedPlan then closeRequest;
        succession first closeRequest then done;
    }
}
