package SysengUC02Save {
    private import SequenceFunctions::isEmpty;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::*;
    private import SysengPlanningTypes::*;
    private import SysengRecordsInterface::StoreReceipt;

    action def SavePlanningCandidate {
        doc /* Submit the completed request and its exact plan through the governed
               store path. The returned receipt belongs to this update. The default
               receipt supplies observations for model-only execution. */
        in item activeRecord : RequestEvidence;
        in item toSave : ImplementationPlan;
        in item completedRecord : RequestEvidence;
        in item modeledReceipt : StoreReceipt;
        out item stored : StoreReceipt = modeledReceipt;
    }

    action def SaveAndReturn {
        doc /* Save the retained candidate, reply to this caller, then close on success. */
        in item receipt : PlanningCallResult;
        in item attempt : PlanningAttempt;
        in item candidate : ImplementationPlan;
        action saveCandidate : SavePlanningCandidate {
            doc /* Retrieve the retained candidate for this ID and attempt to save
                   it and the completed request together. A retry uses the same
                   candidate and original resolved inputs. */
            in item :>> activeRecord = receipt.record;
            in item :>> toSave = candidate;
            in item :>> completedRecord = new RequestEvidence(
                requestId = activeRecord.requestId, callerId = activeRecord.callerId,
                modelRevision = activeRecord.modelRevision, scenarioSelections = activeRecord.scenarioSelections,
                unresolvedSelections = (), rulesUsed = activeRecord.rulesUsed, plan = toSave, closed = true);
            in item :>> modeledReceipt = new StoreReceipt(
                committed = attempt.saveSucceeded, blocker = attempt.saveBlocker);
        }
        action replySaveBlocker {
            doc /* Withhold the plan, report the blocker and ID, and retain the
                   open request and candidate for another save attempt. */
            assign receipt.outcome := "saveBlocker";
            assign receipt.details := saveCandidate.stored.blocker;
            assign receipt.pending := CallRoute::saveRetry;
            assign receipt.record.plan := candidate;
        }
        action returnSavedPlan {
            in item plan : ImplementationPlan[0..1] = saveCandidate.completedRecord.plan;
            doc /* Return the exact saved plan and current ID. */
            assign receipt.outcome := "plan";
            assign receipt.returnedPlan := plan;
            assign receipt.record.plan := plan;
        }
        action closeRequest {
            doc /* Close this ID. Further planning requires a new request. */
            assign receipt.record.closed := true;
        }
        action rejectUnconfirmedSave {
            doc /* Preserve the previously accepted state when a receipt is contradictory. */
            assign receipt.record := ();
        }
        first start then saveCandidate;
        succession first saveCandidate then saveRoute;
        decide saveRoute;
        if saveCandidate.stored.committed and saveCandidate.stored.blocker->isEmpty() then returnSavedPlan;
        if not saveCandidate.stored.committed then replySaveBlocker;
        else rejectUnconfirmedSave;
        succession first replySaveBlocker then done;
        succession first rejectUnconfirmedSave then done;
        succession first returnSavedPlan then closeRequest;
        succession first closeRequest then done;
    }
}
