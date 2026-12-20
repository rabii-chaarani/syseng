package UC02SettlementControl {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02TrustedSettlement::*;
    private import SysengUC02TrustedAcceptance::JudgeTrustedPlanningSettlement;

    part system : Syseng;
    item task : ImplementationTask = new ImplementationTask(sourceElement = "task", prerequisites = (), observableOutcome = "done",
        actions = (), components = (), interfaces = (), verificationCases = (), gapNotes = ());
    item candidate : ImplementationPlan = new ImplementationPlan(tasks = (task));
    item openRecord : RequestEvidence = new RequestEvidence(requestId = "q", callerId = "owner", modelRevision = "pin",
        scenarioSelections = ("scenario"), unresolvedSelections = (), closed = false, plan = candidate, rulesUsed = ());
    item closedRecord : RequestEvidence = new RequestEvidence(requestId = "q", callerId = "owner", modelRevision = "pin",
        scenarioSelections = ("scenario"), unresolvedSelections = (), closed = true, plan = candidate, rulesUsed = ());
    item saveBlocker : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q", outcome = "saveBlocker",
        details = ("store failed"), returnedPlan = (), record = openRecord, pending = CallRoute::saveRetry);
    item returned : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q", outcome = "plan",
        details = (), returnedPlan = candidate, record = closedRecord, pending = CallRoute::refused);
    item refusal : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q", outcome = "refused",
        details = (), returnedPlan = (), record = (), pending = CallRoute::refused);
    item establishedStoreBlocker : ReportableSaveBlocker = new ReportableSaveBlocker(
        originalText = "store failed", boundToReviewedReceipt = true);
    item failureConfirmed : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::failedSaveConfirmed,
        reply = saveBlocker, reportableBlocker = establishedStoreBlocker);
    item returnConfirmed : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::savedAndReturnedConfirmed, reply = returned);
    item uncertain : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::effectUnestablished, reply = returned);
    item wrongInvocation : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = false, observation = PlanningEffectObservation::savedAndReturnedConfirmed, reply = returned);
    item refuseConfirmed : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::domainReply, reply = refusal);
    item contradictory : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::failedSaveConfirmed, reply = returned);
    item aborted : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::abortedBeforeEffect, reply = ());

    item missingBlockerReply : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q",
        outcome = "saveBlocker", details = (), returnedPlan = (), record = openRecord, pending = CallRoute::saveRetry);
    item missingBlocker : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::failedSaveConfirmed, reply = missingBlockerReply);
    item blankBlockerReply : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q",
        outcome = "saveBlocker", details = (""), returnedPlan = (), record = openRecord, pending = CallRoute::saveRetry);
    item blankBlocker : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::failedSaveConfirmed, reply = blankBlockerReply);

    calc def FailureWithBlocker {
        doc /* Create the same attributable failed save with controlled text. */
        in attribute detail : String;
        in item blocker : ReportableSaveBlocker[0..1];
        return item evidence : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
            boundToAdmittedInvocation = true, observation = PlanningEffectObservation::failedSaveConfirmed,
            reply = new PlanningCallResult(recipient = "owner", requestId = "q",
                outcome = "saveBlocker", details = (detail), returnedPlan = (), record = openRecord, pending = CallRoute::saveRetry),
            reportableBlocker = blocker);
    }
    item whitespaceBlocker : TrustedPlanningSettlementEvidence = FailureWithBlocker(" \t\n ", ());
    item unicodeWhitespaceBlocker : TrustedPlanningSettlementEvidence = FailureWithBlocker(" 　", ());
    item paddedText : ReportableSaveBlocker = new ReportableSaveBlocker(
        originalText = "  storage unavailable  ", boundToReviewedReceipt = true);
    item paddedBlocker : TrustedPlanningSettlementEvidence = FailureWithBlocker("  storage unavailable  ", paddedText);
    item mismatchedBlocker : TrustedPlanningSettlementEvidence = FailureWithBlocker("  storage unavailable  ", establishedStoreBlocker);
    item unboundText : ReportableSaveBlocker = new ReportableSaveBlocker(originalText = "store failed", boundToReviewedReceipt = false);
    item unboundBlocker : TrustedPlanningSettlementEvidence = FailureWithBlocker("store failed", unboundText);
    item missingBlockerProof : TrustedPlanningSettlementEvidence = FailureWithBlocker("store failed", ());

    item otherTask : ImplementationTask = new ImplementationTask(sourceElement = "other", prerequisites = (),
        observableOutcome = "done", actions = (), components = (), interfaces = (), verificationCases = (), gapNotes = ());
    item otherPlan : ImplementationPlan = new ImplementationPlan(tasks = (otherTask));
    item differentReturn : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q", outcome = "plan",
        details = (), returnedPlan = otherPlan, record = closedRecord, pending = CallRoute::refused);
    item mismatchedReturn : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::savedAndReturnedConfirmed, reply = differentReturn);

    item taskCopy : ImplementationTask = new ImplementationTask(sourceElement = "task", prerequisites = (), observableOutcome = "done",
        actions = (), components = (), interfaces = (), verificationCases = (), gapNotes = ());
    item copiedPlan : ImplementationPlan = new ImplementationPlan(tasks = (taskCopy));
    item copiedResult : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q", outcome = "plan",
        details = (), returnedPlan = copiedPlan, record = closedRecord, pending = CallRoute::refused);
    item copiedReturn : TrustedPlanningSettlementEvidence = new TrustedPlanningSettlementEvidence(
        boundToAdmittedInvocation = true, observation = PlanningEffectObservation::savedAndReturnedConfirmed, reply = copiedResult);
    item alteredTask : ImplementationTask = new ImplementationTask(sourceElement = "task", prerequisites = (), observableOutcome = "altered",
        actions = (), components = (), interfaces = (), verificationCases = (), gapNotes = ());
    item alteredPlan : ImplementationPlan = new ImplementationPlan(tasks = (alteredTask));

    analysis def CheckSettlement {
        doc /* Observe only the model lifecycle's settlement decision. */
        subject system : Syseng;
        in attribute order : PlanningOrderDisposition;
        in item seen : TrustedPlanningSettlementEvidence[0..1];
        in item retained : ImplementationPlan[0..1];
        return attribute outcome : PlanningSettlement = JudgeTrustedPlanningSettlement(order, "owner", "q", seen, retained);
    }
}
