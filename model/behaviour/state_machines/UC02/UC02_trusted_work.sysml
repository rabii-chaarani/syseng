package SysengUC02TrustedWork {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02TrustedInspection::InspectTrustedPlanningWork;
    private import SysengUC02TrustedSelection::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02TrustedEvents::TrustedPlanningAdmission;
    private import SysengUC02TrustedOwner::MatchesAcceptedOwner;
    private import SysengUC02TrustedOrder::OrderTrustedPlanningCall;

    action def ChooseTrustedPlanningWork {
        doc /* Reserve this invocation once at its live receiver before
               selecting governed work. Cold recovery requires independent
               admission evidence and makes no new persistence guarantee. */
        in item call : TrustedPlanningAdmission;
        in item accepted : PlanningCallResult[0..1];
        in attribute acceptedIdentity : String[0..1];
        in attribute acceptedPin : String[0..1];
        in attribute consumed : String[*];
        out attribute heldInvocations : String[*] = consumed;
        out item selectedWork : TrustedPlanningWorkSelection[0..1];
        out attribute disposition : PlanningOrderDisposition = PlanningOrderDisposition::operationError;

        first start then ownerRoute;
        decide ownerRoute;
        if not consumed->includes(call.invocationId) and MatchesAcceptedOwner(call, accepted, acceptedIdentity, acceptedPin) then reserve;
        else done;
        action reserve { assign heldInvocations := (consumed, call.invocationId); }
        then action classify : OrderTrustedPlanningCall {
            in item :>> incoming = call;
            in attribute :>> caller = call.authenticatedCaller;
            in item :>> observations = call.observations;
        }
        then action retainDisposition {
            assign disposition := classify.disposition;
            if disposition != PlanningOrderDisposition::operationError {
                assign selectedWork := new TrustedPlanningWorkSelection(
                    route = classify.selectRoute.route,
                    accepted = classify.selectRoute.accepted,
                    requestedRevision = classify.selectRoute.requestedRevision,
                    pin = if disposition == PlanningOrderDisposition::refuse ? () else if disposition == PlanningOrderDisposition::saveRetainedCandidate ? classify.selectRoute.retainedPin
                        else classify.verifyRevision.pin,
                    revision = if ChecksSelections(disposition) ? classify.verifyRevision.revision else (),
                    selections = if ChecksSelections(disposition) ? classify.checkPlanInputs.verifySelections.selected else (),
                    unresolved = if ChecksSelections(disposition) ? classify.checkPlanInputs.verifySelections.unresolved else (),
                    rules = if disposition == PlanningOrderDisposition::inspectAndBuild ? classify.checkPlanInputs.verifyRules.resolved else (),
                    blocker = if disposition == PlanningOrderDisposition::reportRuleBlocker ? classify.checkPlanInputs.verifyRules.blocker else (),
                    proposed = (), candidateForEffect = (), saveIntent = ());
            }
        }
        then workRoute;
        decide workRoute;
        if disposition == PlanningOrderDisposition::inspectAndBuild then inspectAndBuild;
        if disposition == PlanningOrderDisposition::saveRetainedCandidate then retainCandidate;
        else done;
        action inspectAndBuild : InspectTrustedPlanningWork {
            in item :>> selected = selectedWork;
            in attribute :>> caller = call.authenticatedCaller;
            in attribute :>> requestId = call.requestIdentity;
        }
        then action prepareInspectedEffect {
            assign selectedWork.proposed := inspectAndBuild.inspected;
            assign selectedWork.candidateForEffect := inspectAndBuild.candidate;
        }
        then saveReady;
        action retainCandidate { assign selectedWork.candidateForEffect := selectedWork.accepted.plan; }
        then saveReady;
        merge saveReady;
        then action issueSaveIntent {
            assign selectedWork.saveIntent := if selectedWork.candidateForEffect->isEmpty() ? () else
                new TrustedPlanningSaveIntent(invocationId = call.invocationId,
                    record = if disposition == PlanningOrderDisposition::saveRetainedCandidate ? selectedWork.accepted
                        else selectedWork.proposed.record,
                    candidate = selectedWork.candidateForEffect);
        }
        then done;
    }

    calc def ChecksSelections {
        doc /* Only these routes performed the selection action. */
        in attribute disposition : PlanningOrderDisposition;
        return attribute performed : Boolean =
            disposition == PlanningOrderDisposition::inspectAndBuild or
            disposition == PlanningOrderDisposition::reportUnresolvedSelections or
            disposition == PlanningOrderDisposition::recommendRules or
            disposition == PlanningOrderDisposition::reportRuleBlocker;
    }
}
