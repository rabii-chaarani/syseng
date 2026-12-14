package SysengUC02Admission {
    private import SequenceFunctions::*;
    private import SysengUC02Selections::SelectedScenarios;
    private import ScalarValues::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;

    calc def RouteCall {
        doc /* Select the permitted continuation for the caller and ID. */
        in ref incoming : PlanningCall;
        in attribute caller : String;
        in ref record : PlanningRecord[0..1];
        in attribute pending : CallRoute;
        in attribute requestId : String;
        return attribute route : CallRoute = if incoming istype NewPlanningCall ? CallRoute::fresh else
            if record->isEmpty() ? CallRoute::refused else
            if record.closed or record.callerId != caller or
               record.requestId != requestId ? CallRoute::refused else pending;
    }

    action def AdmitPlanningCall {
        doc /* Resume work only for the caller who owns the open ID. */
        in item incoming : PlanningCall;
        in attribute caller : String;
        in item attempt : PlanningAttempt;
        out item receipt : PlanningCallResult;
        out attribute route : CallRoute;
        attribute selections : String[*];
        attribute revision : String[0..1];
        attribute requestId : String;
        out item retainedCandidate : ImplementationPlan[0..1];
        first start;
        then action classify {
            assign requestId := if incoming istype NewPlanningCall ? attempt.allocatedId
                else (incoming as PlanningFollowUp).requestId;
            assign route := RouteCall(incoming, caller, attempt.record, attempt.pending, requestId);
            assign selections := if route == CallRoute::refused ? () else SelectedScenarios(incoming, attempt.record, route);
            assign revision := if route == CallRoute::fresh ? (incoming as NewPlanningCall).modelRevision
                else if route == CallRoute::refused ? () else attempt.record.modelRevision;
            assign receipt := new PlanningCallResult(recipient = caller, requestId = requestId,
                outcome = "refused", details = (), returnedPlan = (), pending = route, record =
                    if route == CallRoute::refused ? () else new RequestEvidence(rulesUsed = if route == CallRoute::saveRetry ? attempt.record.rulesUsed else (),
                        requestId = requestId,
                        callerId = caller, modelRevision = revision, scenarioSelections = selections,
                        unresolvedSelections = (), closed = false, plan = ()));
            assign retainedCandidate := if route == CallRoute::saveRetry ? attempt.record.plan else ();
        }
        then done;
    }
}

package SysengUC02Workflow {
    private import ScalarValues::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Admission::AdmitPlanningCall;
    private import SysengUC02Attempt::*;
    private import SysengUC02Selections::PrepareSelections;
    private import SysengUC02Candidate::BuildCandidate;
    private import SysengUC02Save::SaveAndReturn;
    private import SysengUC02::GenerateAnImplementationPlan;
    private import SysengSystem::Syseng;

    action def GenerateImplementationPlanWorkflow {
        doc /* One direct call by an AI agent or engineer. Each reply goes only to
               the caller. Open requests retain the original caller, ID, revision
               and valid selections across calls. */
        in item planningInput : PlanningCall;
        in attribute callerId : String;
        in item observationSet : PlanningAttempt;
        out item result : PlanningCallResult;
        action admitCall : AdmitPlanningCall {
            in item :>> incoming = planningInput;
            in attribute :>> caller = callerId;
            in item :>> attempt = observationSet;
        }
        action prepare : PrepareSelections {
            in item :>> receipt = admitCall.receipt;
            in item :>> attempt = observationSet;
        }
        action build : BuildCandidate {
            in item :>> callReceipt = admitCall.receipt;
            in item :>> attemptData = observationSet;
        }
        action save : SaveAndReturn {
            in item :>> receipt = admitCall.receipt;
            in item :>> attempt = observationSet;
            in item :>> candidate = if admitCall.route == CallRoute::saveRetry ?
                admitCall.retainedCandidate else build.candidate;
        }
        action refuseContinuation { doc /* Reply with refusal and preserve the existing record. */ }
        first start then admitCall;
        succession first admitCall then exposeResult;
        action exposeResult { assign result := admitCall.receipt; }
        then callRoute;
        decide callRoute;
        if admitCall.route == CallRoute::fresh or admitCall.route == CallRoute::correction then prepare;
        if admitCall.route == CallRoute::ruleRetry then planningReady;
        if admitCall.route == CallRoute::saveRetry then saveReady;
        else refuseContinuation;
        succession first refuseContinuation then done;
        succession first prepare then selectionRoute;
        decide selectionRoute;
        if prepare.ready then planningReady;
        else done;
        merge planningReady;
        then build;
        succession first build then candidateRoute;
        decide candidateRoute;
        if build.candidate->notEmpty() then saveReady;
        else done;
        merge saveReady;
        then save;
        succession first save then done;
    }

    part syseng : Syseng { perform action plan : GenerateImplementationPlanWorkflow; }
    dependency useCaseTrace from GenerateImplementationPlanWorkflow to GenerateAnImplementationPlan;
}
