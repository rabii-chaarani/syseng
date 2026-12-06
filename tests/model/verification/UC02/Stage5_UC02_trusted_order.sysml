package UC02TrustedOrderControl {
    private import SysengSystem::Syseng;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Observations::*;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02TrustedOrder::OrderTrustedPlanningCall;
    private import UC02EvidenceOrderControl::*;

    part product : Syseng;
    item fresh : NewPlanningCall = new NewPlanningCall(modelRevision = "revision", scenarioSelections = ("scenario"));
    item freshUnresolved : NewPlanningCall = new NewPlanningCall(modelRevision = "revision", scenarioSelections = ("wrong"));
    item retry : PlanningFollowUp = new PlanningFollowUp(requestId = "request", corrections = ());
    item task : ImplementationTask = new ImplementationTask(sourceElement = "task", prerequisites = (), observableOutcome = "done",
        actions = (), components = (), interfaces = (), verificationCases = (), gapNotes = ());
    item plan : ImplementationPlan = new ImplementationPlan(tasks = (task));
    item savedCandidate : RequestEvidence = new RequestEvidence(requestId = "request", callerId = "owner", modelRevision = "revision",
        scenarioSelections = ("scenario"), unresolvedSelections = (), closed = false, plan = plan, rulesUsed = ());
    item closedRequest : RequestEvidence = new RequestEvidence(requestId = "request", callerId = "owner", modelRevision = "revision",
        scenarioSelections = ("scenario"), unresolvedSelections = (), closed = true, plan = plan, rulesUsed = ());
    item onlyEmpty : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = (), pending = CallRoute::refused, pinnedRevisionKey = ());
    item activeSave : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = savedCandidate, pending = CallRoute::saveRetry, pinnedRevisionKey = "immutable");
    item noPinRules : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = savedCandidate, pending = CallRoute::ruleRetry, pinnedRevisionKey = ());
    item activeClosed : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = closedRequest, acceptedClosureEstablished = true, pending = CallRoute::refused, pinnedRevisionKey = "immutable");

    item readyInputs : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = (), revision = matching, configuration = nonempty, resolution = resolved);
    item noRules : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = (), revision = matching, configuration = (), resolution = ());
    item revisionUnavailable : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = (), revision = absent, configuration = (), resolution = ());
    item closedOutage : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = onlyEmpty, durable = activeClosed, revision = (), configuration = (), resolution = ());
    item saveOutage : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = activeSave, durable = onlyEmpty, revision = (), configuration = (), resolution = ());
    item unpinnedRetry : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = noPinRules, durable = onlyEmpty, revision = matching, configuration = nonempty, resolution = resolved);
    item unverifiedLookup : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = onlyEmpty, revision = matching, configuration = nonempty, resolution = resolved);

    item correctedRevision : PlanningRevision = new PlanningRevision(revisionKey = "revision",
        scenarioNames = ("legacyValid", "scenario"), declaredLinks = (), indeterminateOrderFor = (), tasksByIdentity = ());
    item correctionPin : PlanningRevisionObservation = new PlanningRevisionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, requestedKey = "revision", pinnedKey = "immutable", revision = correctedRevision);
    item correctionRecord : RequestEvidence = new RequestEvidence(requestId = "request", callerId = "owner", modelRevision = "revision",
        scenarioSelections = ("legacyValid", "previousUnresolved"), unresolvedSelections = ("previousUnresolved"),
        closed = false, plan = (), rulesUsed = ());
    item correct : PlanningFollowUp = new PlanningFollowUp(requestId = "request",
        corrections = (new ScenarioSelectionCorrection(unresolvedSelection = "previousUnresolved", replacementSelection = "scenario")));
    item liveCorrection : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = correctionRecord, pending = CallRoute::correction, pinnedRevisionKey = "immutable");
    item currentRuleRecord : RequestEvidence = new RequestEvidence(requestId = "request", callerId = "owner", modelRevision = "revision",
        scenarioSelections = ("scenario"), unresolvedSelections = (), closed = false, plan = (), rulesUsed = ());
    item liveRuleRetry : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = currentRuleRecord, pending = CallRoute::ruleRetry, pinnedRevisionKey = "immutable");
    item correctionInputs : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = liveCorrection, durable = onlyEmpty, revision = correctionPin, configuration = nonempty, resolution = resolved);
    item ruleRetryNowEmpty : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = liveRuleRetry, durable = onlyEmpty, revision = matching, configuration = empty, resolution = ());

    item unconfirmedClosed : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established,
        boundToAdmittedCall = true, record = closedRequest, pending = CallRoute::refused, pinnedRevisionKey = "immutable");
    item mismatchScope : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established,
        boundToAdmittedCall = false, record = (), pending = CallRoute::refused, pinnedRevisionKey = ());
    item invalidOpenRoute : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established,
        boundToAdmittedCall = true, record = currentRuleRecord, pending = CallRoute::fresh, pinnedRevisionKey = "immutable");
    item blankPin : ScopedPlanningObservation = new ScopedPlanningObservation(status = AcquisitionStatus::established,
        boundToAdmittedCall = true, record = currentRuleRecord, pending = CallRoute::ruleRetry, pinnedRevisionKey = "");
    item uncertainClosure : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = onlyEmpty, durable = unconfirmedClosed, revision = (), configuration = (), resolution = ());
    item wrongScope : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = mismatchScope, durable = onlyEmpty, revision = (), configuration = (), resolution = ());
    item invalidRoute : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = invalidOpenRoute, durable = onlyEmpty, revision = matching, configuration = nonempty, resolution = resolved);
    item blankPinEvidence : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = blankPin, durable = onlyEmpty, revision = matching, configuration = nonempty, resolution = resolved);
    item verifiedUnknown : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = onlyEmpty, durable = onlyEmpty, revision = (), configuration = (), resolution = ());

    item contradictsPriorSelection : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = liveCorrection, durable = onlyEmpty, revision = matching, configuration = nonempty, resolution = resolved);
    item unboundRevision : PlanningRevisionObservation = new PlanningRevisionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = false, requestedKey = "revision",
        pinnedKey = "immutable", revision = ());
    item wrongRevisionScope : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = (), revision = unboundRevision, configuration = nonempty, resolution = resolved);
    item blankRuleBlocker : PlanningRuleResolutionObservation = new PlanningRuleResolutionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, configurationKey = "cfg",
        pinnedKey = "immutable", rules = (), blocker = "");
    item unestablishedRuleBlocker : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = (), revision = matching, configuration = nonempty, resolution = blankRuleBlocker);

    analysis def CheckTrustedOrder {
        doc /* Controlled workflow-order verdict and path for one admitted call. */
        subject system : Syseng;
        in item incoming : PlanningCall;
        in item evidence : PlanningWorkflowObservations;
        action assess : OrderTrustedPlanningCall {
            in item :>> incoming = CheckTrustedOrder::incoming;
            in attribute :>> caller = "owner";
            in item :>> observations = evidence;
        }
        return attribute destination : PlanningOrderDisposition = assess.disposition;
    }
}
