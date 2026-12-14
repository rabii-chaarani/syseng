package SysengUC02SaveVerificationExecution {
    private import ScalarValues::Boolean;
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject;
    private import SysengUC02Dispatch::StartPlanning;
    private import VerificationCases::VerdictKind;

    analysis def ObservePlanSave {
        doc /* Observe the plan and record and delimit the modeled save trace. */
        subject system : PlanningVerificationSubject;
        in item request : StartPlanning;
        out attribute observedId : String;
        out attribute reply : String;
        out attribute matchedCandidate : Boolean;
        out attribute closed : Boolean;
        out attribute captureComplete : Boolean;
        objective { doc /* Exercise the modeled save and return path. */ }

        first start;
        then action beginScope;
        then send request to system;
        then accept after 1 [SI::s];
        then action endScope {
            assign observedId := system.life.latestReply.requestId;
            assign reply := system.life.latestReply.outcome;
            assign matchedCandidate := system.life.latestReply.returnedPlan->notEmpty()
                and system.life.latestReply.returnedPlan == system.life.lastAccepted.record.plan;
            assign closed := system.life.lastAccepted.record.closed;
            assign captureComplete := observedId->notEmpty() and reply->notEmpty();
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if observedId == request.observations.allocatedId and reply == "plan"
                and matchedCandidate and closed
            ? VerdictKind::pass else VerdictKind::fail;
    }

    analysis def CheckSaveOrder {
        doc /* Judge the bounded action trace from the same save observation. */
        subject system : PlanningVerificationSubject;
        in attribute complete : Boolean;
        in attribute steps : String[*] ordered nonunique;
        objective { doc /* Compare the save, reply and closure sequence. */ }

        return verdict : VerdictKind =
            if not complete ? VerdictKind::inconclusive
            else if steps == ("saveCandidate", "returnSavedPlan", "closeRequest")
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification from SysengUC02Verification::VerifyRequestAndPlanSavedBeforeReturn
        to ObservePlanSave;
}
