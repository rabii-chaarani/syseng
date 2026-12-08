package Stage9UC02ContinuationFixtures {
    private import SysengSystem::Syseng;
    private import SysengUC02ContinuationInputExecution::ContinuationInputExample;
    private import SysengUC02ContinuationSaveExecution::ContinuationSaveExample;

    part product : Syseng;

    item missingRules : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::fresh,
        observations = UC02TrustedOrderControl::noRules,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::operationError,
        expectedSelections = (),
        expectedPin = ());

    item foreignRevision : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::fresh,
        observations = UC02TrustedOrderControl::wrongRevisionScope,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::operationError,
        expectedSelections = (),
        expectedPin = ());

    item unconfirmedRule : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::fresh,
        observations = UC02TrustedOrderControl::unestablishedRuleBlocker,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::operationError,
        expectedSelections = (),
        expectedPin = ());

    item unpinnedRules : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::retry,
        observations = UC02TrustedOrderControl::unpinnedRetry,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::operationError,
        expectedSelections = (),
        expectedPin = ());

    item conflictingCorrection : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::correct,
        observations = UC02TrustedOrderControl::contradictsPriorSelection,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::operationError,
        expectedSelections = (),
        expectedPin = ());

    item unavailableRevision : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::fresh,
        observations = UC02TrustedOrderControl::revisionUnavailable,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::closeUnavailableRevision,
        expectedSelections = (),
        expectedPin = ());

    item emptyRules : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::retry,
        observations = UC02TrustedOrderControl::ruleRetryNowEmpty,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::recommendRules,
        expectedSelections = ("scenario"),
        expectedPin = "immutable");

    item pinnedCorrection : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::correct,
        observations = UC02TrustedOrderControl::correctionInputs,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::inspectAndBuild,
        expectedSelections = ("legacyValid", "scenario"),
        expectedPin = "immutable");

    item verifiedSnapshot : ContinuationInputExample = new ContinuationInputExample(
        call = UC02TrustedOrderControl::fresh,
        observations = UC02TrustedOrderControl::readyInputs,
        expected = SysengUC02EvidenceOrder::PlanningOrderDisposition::inspectAndBuild,
        expectedSelections = ("scenario"),
        expectedPin = "immutable");

    item confirmedNonCommit : ContinuationSaveExample = new ContinuationSaveExample(
        fence = UC02Stage7SaveReceiptFixtures::failedRetained,
        intent = UC02Stage7SaveReceiptFixtures::admittedSave,
        receipt = UC02Stage7SaveReceiptFixtures::failed,
        reply = UC02Stage7SaveReceiptFixtures::failedReply,
        identity = "open",
        diagnostic = UC02Stage7SaveReceiptFixtures::verified,
        delivered = (),
        expected = SysengUC02TrustedSettlement::PlanningEffectObservation::failedSaveConfirmed);

    item exactDelivery : ContinuationSaveExample = new ContinuationSaveExample(
        fence = UC02Stage7SaveReceiptFixtures::publicationPending,
        intent = UC02Stage7SaveReceiptFixtures::admittedSave,
        receipt = UC02Stage7SaveReceiptFixtures::committed,
        reply = UC02Stage7SaveReceiptFixtures::planReply,
        identity = "accepted-record",
        diagnostic = (),
        delivered = UC02Stage7SaveReceiptFixtures::delivered,
        expected = SysengUC02TrustedSettlement::PlanningEffectObservation::savedAndReturnedConfirmed);

    item unprovedDelivery : ContinuationSaveExample = new ContinuationSaveExample(
        fence = UC02Stage7SaveReceiptFixtures::publicationPending,
        intent = UC02Stage7SaveReceiptFixtures::admittedSave,
        receipt = UC02Stage7SaveReceiptFixtures::committed,
        reply = UC02Stage7SaveReceiptFixtures::planReply,
        identity = "accepted-record",
        diagnostic = (),
        delivered = UC02Stage7SaveReceiptFixtures::publicationUnproved,
        expected = SysengUC02TrustedSettlement::PlanningEffectObservation::effectUnestablished);

    item wrongDeliveredId : ContinuationSaveExample = new ContinuationSaveExample(
        fence = UC02Stage7SaveReceiptFixtures::publicationPending,
        intent = UC02Stage7SaveReceiptFixtures::admittedSave,
        receipt = UC02Stage7SaveReceiptFixtures::committed,
        reply = UC02Stage7SaveReceiptFixtures::planReply,
        identity = "accepted-record",
        diagnostic = (),
        delivered = UC02Stage7SaveReceiptFixtures::wrongDeliveredRequest,
        expected = SysengUC02TrustedSettlement::PlanningEffectObservation::effectUnestablished);
}
