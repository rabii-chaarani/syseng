package UC02Stage7SaveReceiptFixtures {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengWorkflowContracts::*;
    private import SysengRecordsInterface::StoreReceipt;
    private import SysengRecordsInterface::PlanningSaveReadReceipt;
    private import SysengUC02SaveReconciliation::ReconcilePlanningStoreResult;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02SaveEvidence::VerifiedPlanningSaveDisposition;
    private import SysengUC02SaveOwnerReceipt::PlanningSaveEffectForOwner;
    private import SysengUC02Attempt::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02TrustedSelection::*;
    private import SysengUC02TrustedSaveRecovery::RecordedPlanningSaveContext;
    private import SysengUC02TrustedRetryQueue::*;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02SaveCheckpoint::*;
    private import SysengUC02SaveApplicationReceipt::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02TrustedSettlement::PlanningEffectObservation;
    private import SysengUC02TrustedEvents::*;
    private import SysengUC02PlanningAdmission::*;
    private import SysengUC02PlanningInputReads::*;
    private import SysengUC02StoreReceiptChecks::*;
    private import SysengUC02Interface::*;
    private import SysengUC02Observations::PlanningWorkflowObservations;

    part product : Syseng;
    item engineer : AuthenticatedCaller = new AuthenticatedCaller(principalId = "engineer", projectId = "project", role = CallerRole::engineer);
    item otherProject : AuthenticatedCaller = new AuthenticatedCaller(principalId = "engineer", projectId = "elsewhere", role = CallerRole::engineer);
    item agentRole : AuthenticatedCaller = new AuthenticatedCaller(principalId = "engineer", projectId = "project", role = CallerRole::agent);

    calc def BoundSave {
        doc /* Vary one independently matched part of the admitted store effect. */
        in item caller : AuthenticatedCaller;
        in attribute sequenceId : String;
        in attribute payload : String;
        in attribute pin : String;
        return item saveKey : PlanningSaveExchange = new PlanningSaveExchange(
            exchange = new EvidenceExchange(invocationId = "invocation", requestId = sequenceId),
            caller = caller, effectId = "store-1", planningRequestId = "plan-1", payloadId = payload, pinnedRevisionKey = pin);
    }
    item expected : PlanningSaveExchange = BoundSave(engineer, "exchange", "ordered-plan", "pinned-revision");
    item wrongScope : PlanningSaveExchange = BoundSave(otherProject, "exchange", "ordered-plan", "pinned-revision");
    item wrongRole : PlanningSaveExchange = BoundSave(agentRole, "exchange", "ordered-plan", "pinned-revision");
    item stale : PlanningSaveExchange = BoundSave(engineer, "previous-exchange", "ordered-plan", "pinned-revision");
    item changedPayload : PlanningSaveExchange = BoundSave(engineer, "exchange", "different-plan", "pinned-revision");

    item changedPin : PlanningSaveExchange = BoundSave(engineer, "exchange", "ordered-plan", "different-pin");

    calc def StoreObservation {
        doc /* Build matched and unmatched store responses for the same admitted request. */
        in item saveKey : PlanningSaveExchange;
        in attribute committed : Boolean;
        in attribute status : PlanningStoreDisposition;
        in attribute detail : String[0..1];
        return item receipt : StoreReceipt = new StoreReceipt(committed = committed, blocker = detail,
            planningResult = new PlanningStoreResult(saved = saveKey, receiptId = "receipt-1", disposition = status,
                diagnosticBytesBase64 = if detail->notEmpty() ? "IGRpc2sgdW5hdmFpbGFibGUg" else ()));
    }
    item failed : StoreReceipt = StoreObservation(expected, false, PlanningStoreDisposition::notCommitted, " disk unavailable ");
    item committed : StoreReceipt = StoreObservation(expected, true, PlanningStoreDisposition::committed, ());
    item contradictory : StoreReceipt = StoreObservation(expected, true, PlanningStoreDisposition::notCommitted, " disk unavailable ");
    item wrongScopeReceipt : StoreReceipt = StoreObservation(wrongScope, false, PlanningStoreDisposition::notCommitted, " disk unavailable ");
    item wrongRoleReceipt : StoreReceipt = StoreObservation(wrongRole, false, PlanningStoreDisposition::notCommitted, " disk unavailable ");
    item staleReceipt : StoreReceipt = StoreObservation(stale, false, PlanningStoreDisposition::notCommitted, " disk unavailable ");
    item changedPinCommit : StoreReceipt = StoreObservation(changedPin, true, PlanningStoreDisposition::committed, ());
    item changedPinReceipt : StoreReceipt = StoreObservation(changedPin, false, PlanningStoreDisposition::notCommitted, " disk unavailable ");
    item changedPayloadReceipt : StoreReceipt = StoreObservation(changedPayload, false, PlanningStoreDisposition::notCommitted, " disk unavailable ");
    item incompleteFailure : StoreReceipt = StoreObservation(expected, false, PlanningStoreDisposition::notCommitted, ());
    item unrelatedFailure : StoreReceipt = StoreObservation(expected, false, PlanningStoreDisposition::notCommitted, "different detail");
    item unknown : StoreReceipt = StoreObservation(expected, false, PlanningStoreDisposition::unresolved, ());
    item legacyReceipt : StoreReceipt = new StoreReceipt(committed = false, blocker = " disk unavailable ", planningResult = ());

    calc def DiagnosticObservation {
        doc /* Vary exact text, store receipt identity and independent content verification. */
        in attribute receipt : String;
        in attribute detail : String;
        in attribute utf8 : Boolean;
        in attribute meaningful : Boolean;
        in attribute encoded : String;
        return item witness : PlanningDiagnosticVerification = new PlanningDiagnosticVerification(
            receiptId = receipt, originalDetail = detail, originalBytesBase64 = encoded, validOriginalUTF8 = utf8,
            hasReportableContent = meaningful);
    }
    item verified : PlanningDiagnosticVerification = DiagnosticObservation("receipt-1", " disk unavailable ", true, true, "IGRpc2sgdW5hdmFpbGFibGUg");
    item trimmed : PlanningDiagnosticVerification = DiagnosticObservation("receipt-1", "disk unavailable", true, true, "IGRpc2sgdW5hdmFpbGFibGUg");
    item badEncoding : PlanningDiagnosticVerification = DiagnosticObservation("receipt-1", " disk unavailable ", false, true, "IGRpc2sgdW5hdmFpbGFibGUg");
    item badContent : PlanningDiagnosticVerification = DiagnosticObservation("receipt-1", " disk unavailable ", true, false, "IGRpc2sgdW5hdmFpbGFibGUg");
    item wrongDiagnosticReceipt : PlanningDiagnosticVerification = DiagnosticObservation("old-receipt", " disk unavailable ", true, true, "IGRpc2sgdW5hdmFpbGFibGUg");

    item wrongDiagnosticBytes : PlanningDiagnosticVerification = DiagnosticObservation(
        "receipt-1", " disk unavailable ", true, true, "b3RoZXI=");

    item taskA : ImplementationTask = new ImplementationTask(sourceElement = "Review", prerequisites = (),
        observableOutcome = "Reviewed", actions = (), components = (), interfaces = (), verificationCases = (), gapNotes = ());
    item taskB : ImplementationTask = new ImplementationTask(sourceElement = "Publish", prerequisites = ("Review"),
        observableOutcome = "Published", actions = (), components = (), interfaces = (), verificationCases = (), gapNotes = ());
    item savedPlan : ImplementationPlan = new ImplementationPlan(tasks = (taskA, taskB));
    item reversedPlan : ImplementationPlan = new ImplementationPlan(tasks = (taskB, taskA));
    item savedRequest : RequestEvidence = new RequestEvidence(requestId = "plan-1", callerId = "engineer",
        modelRevision = "revision", scenarioSelections = ("review"), unresolvedSelections = (), closed = false,
        plan = savedPlan, rulesUsed = ());
    item closedRequest : RequestEvidence = new RequestEvidence(requestId = "plan-1", callerId = "engineer",
        modelRevision = "revision", scenarioSelections = ("review"), unresolvedSelections = (), closed = true,
        plan = savedPlan, rulesUsed = ());
    item admittedSave : TrustedPlanningSaveIntent = new TrustedPlanningSaveIntent(invocationId = "invocation",
        record = savedRequest, candidate = savedPlan);

    calc def PublicationObservation {
        doc /* A matching plan was or was not established at the caller. */
        in item saveKey : PlanningSaveExchange;
        in attribute receipt : String;
        in attribute delivered : Boolean;
        in item plan : ImplementationPlan[0..1];
        return item proof : PlanningReplyPublicationEvidence = new PlanningReplyPublicationEvidence(
            saved = saveKey, storeReceiptId = receipt, acceptedStateIdentity = "accepted-record", deliveredToAdmittedCaller = delivered,
            deliveredRequestId = saveKey.planningRequestId, deliveredPlan = plan);
    }
    item delivered : PlanningReplyPublicationEvidence = PublicationObservation(expected, "receipt-1", true, savedPlan);
    item publicationUnproved : PlanningReplyPublicationEvidence = PublicationObservation(expected, "receipt-1", false, ());
    item wrongPublication : PlanningReplyPublicationEvidence = PublicationObservation(changedPayload, "receipt-1", true, savedPlan);
    item wrongPublicationReceipt : PlanningReplyPublicationEvidence = PublicationObservation(expected, "old-receipt", true, savedPlan);
    item changedPinPublication : PlanningReplyPublicationEvidence = PublicationObservation(changedPin, "receipt-1", true, savedPlan);
    item wrongDeliveredRequest : PlanningReplyPublicationEvidence = new PlanningReplyPublicationEvidence(
        saved = expected, storeReceiptId = "receipt-1", acceptedStateIdentity = "accepted-record",
        deliveredToAdmittedCaller = true, deliveredRequestId = "other-request", deliveredPlan = savedPlan);
    item changedDeliveredPlan : PlanningReplyPublicationEvidence = PublicationObservation(expected, "receipt-1", true, reversedPlan);

    calc def OwnerReply {
        doc /* Exercise projection of a verified result to the same caller. */
        in attribute recipient : String;
        in attribute key : String;
        in attribute outcome : String;
        in attribute detail : String[*];
        in item record : RequestEvidence[0..1];
        in item plan : ImplementationPlan[0..1];
        return item reply : PlanningCallResult = new PlanningCallResult(
            recipient = recipient, requestId = key, outcome = outcome, details = detail,
            returnedPlan = plan, record = record,
            pending = if outcome == "saveBlocker" ? CallRoute::saveRetry else CallRoute::refused);
    }
    item failedReply : PlanningCallResult = OwnerReply("engineer", "plan-1", "saveBlocker", " disk unavailable ", savedRequest, ());
    item modifiedReply : PlanningCallResult = OwnerReply("engineer", "plan-1", "saveBlocker", "disk unavailable", savedRequest, ());
    item foreignReply : PlanningCallResult = OwnerReply("other", "plan-1", "saveBlocker", " disk unavailable ", savedRequest, ());
    item wrongRequestReply : PlanningCallResult = OwnerReply("engineer", "other-plan", "saveBlocker", " disk unavailable ", savedRequest, ());
    item planReply : PlanningCallResult = OwnerReply("engineer", "plan-1", "plan", (), closedRequest, savedPlan);
    item emptyPlanReply : PlanningCallResult = OwnerReply("engineer", "plan-1", "plan", (), (), ());
    item changedPlanReply : PlanningCallResult = OwnerReply("engineer", "plan-1", "plan", (), closedRequest, reversedPlan);

    analysis def CheckOwnerReceipt {
        doc /* Observe the correlated owner event rather than the provider's raw claims. */
        subject system : Syseng;
        in item seen : StoreReceipt[0..1];
        in attribute authority : Boolean;
        in item reply : PlanningCallResult[0..1];
        in attribute accepted : String[0..1];
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        in item publication : PlanningReplyPublicationEvidence[0..1];
        in item current : PlanningSaveEffectState;
        in attribute ownerPin : String;
        ref notice = PlanningSaveEffectForOwner(current, admittedSave, seen, authority, ownerPin, reply, accepted, diagnostic, publication);
        return attribute observation : PlanningEffectObservation =
            if notice.invocationId != expected.exchange.invocationId ?
                PlanningEffectObservation::effectUnestablished else notice.evidence.observation;
    }

    calc def AdmissionFor {
        doc /* Vary authority and ownership independently of the caller's selection. */
        in item caller : AuthenticatedCaller;
        in attribute owner : String;
        in attribute priorEffects : PlanningRequestEffectAuthority;
        in attribute fresh : PlanningInvocationAuthority;
        in attribute exchangeId : String;
        in attribute selectedRevision : String;
        return item evidence : PlanningAdmissionEnvelope = new PlanningAdmissionEnvelope(
            proof = new PlanningAdmissionProof(
                exchange = new EvidenceExchange(invocationId = "invocation", requestId = exchangeId),
                caller = caller, ownerIdentity = owner, requestIdentity = "plan-1"),
            admission = new TrustedPlanningStart(invocationId = "invocation", requestIdentity = "plan-1",
                authenticatedCaller = caller.principalId, admittedToOwner = true,
                priorEffects = priorEffects, invocationAuthority = fresh,
                observations = new PlanningWorkflowObservations(live = (), durable = (), revision = (),
                    configuration = (), resolution = ()),
                recoveredAccepted = (), recoveredStateIdentity = (), modelRevision = selectedRevision,
                scenarioSelections = ("review")));
    }
    item admitted : PlanningAdmissionEnvelope = AdmissionFor(engineer, "owner", PlanningRequestEffectAuthority::settled, PlanningInvocationAuthority::unused, "admission-exchange", "revision");
    item foreignAdmission : PlanningAdmissionEnvelope = AdmissionFor(otherProject, "owner", PlanningRequestEffectAuthority::settled, PlanningInvocationAuthority::unused, "admission-exchange", "revision");
    item roleAdmission : PlanningAdmissionEnvelope = AdmissionFor(agentRole, "owner", PlanningRequestEffectAuthority::settled, PlanningInvocationAuthority::unused, "admission-exchange", "revision");
    item wrongOwnerAdmission : PlanningAdmissionEnvelope = AdmissionFor(engineer, "different", PlanningRequestEffectAuthority::settled, PlanningInvocationAuthority::unused, "admission-exchange", "revision");
    item unresolvedAdmission : PlanningAdmissionEnvelope = AdmissionFor(engineer, "owner", PlanningRequestEffectAuthority::unresolved, PlanningInvocationAuthority::unused, "admission-exchange", "revision");
    item replayedAdmission : PlanningAdmissionEnvelope = AdmissionFor(engineer, "owner", PlanningRequestEffectAuthority::settled, PlanningInvocationAuthority::alreadyUsed, "admission-exchange", "revision");

    item staleAdmission : PlanningAdmissionEnvelope = AdmissionFor(engineer, "owner", PlanningRequestEffectAuthority::settled,
        PlanningInvocationAuthority::unused, "old-admission", "revision");
    item substitutedAdmission : PlanningAdmissionEnvelope = AdmissionFor(engineer, "owner", PlanningRequestEffectAuthority::settled,
        PlanningInvocationAuthority::unused, "admission-exchange", "other-revision");
    item expectedStart : StartPlanning = new StartPlanning(modelRevision = "revision", scenarioSelections = ("review"));

    analysis def CheckAdmission {
        doc /* Compare the envelope against independent current dispatch evidence. */
        subject system : Syseng;
        in item candidate : PlanningAdmissionEnvelope;
        in attribute authority : Boolean;
        in attribute invocation : String;
        return attribute accepted : Boolean =
            MatchesPlanningAdmissionDispatch(candidate, engineer,
                new EvidenceExchange(invocationId = invocation, requestId = "admission-exchange"),
                expectedStart, "owner", "plan-1", authority);
    }

    analysis def CheckContinuation {
        doc /* The exact typed continuation still has to name the independently
               established request owner identity. */
        subject system : Syseng;
        in attribute bodyRequest : String;
        item submitted : ContinuePlanning = new ContinuePlanning(requestId = bodyRequest, corrections = ());
        item envelope : PlanningAdmissionEnvelope = new PlanningAdmissionEnvelope(
            proof = admitted.proof,
            admission = new TrustedPlanningContinuation(invocationId = admitted.admission.invocationId,
                requestIdentity = "plan-1", authenticatedCaller = engineer.principalId, admittedToOwner = true,
                priorEffects = PlanningRequestEffectAuthority::settled, invocationAuthority = PlanningInvocationAuthority::unused,
                observations = admitted.admission.observations, recoveredAccepted = (), recoveredStateIdentity = (),
                requestId = bodyRequest, corrections = ()));
        return attribute accepted : Boolean = MatchesPlanningAdmissionDispatch(
            envelope, engineer, admitted.proof.exchange, submitted, "owner", "plan-1", true);
    }

    item durableRequest : PlanningInputReadKey = new PlanningInputReadKey(
        exchange = new EvidenceExchange(invocationId = "invocation", requestId = "durable-read"),
        caller = engineer, planningRequestId = "plan-1", kind = PlanningInputReadKind::durableAcceptedRequest,
        revisionKey = (), pinnedRevisionKey = "pin", configurationIdentity = ());
    item staleRead : PlanningInputReadKey = new PlanningInputReadKey(
        exchange = new EvidenceExchange(invocationId = "invocation", requestId = "old-read"),
        caller = engineer, planningRequestId = "plan-1", kind = PlanningInputReadKind::durableAcceptedRequest,
        revisionKey = (), pinnedRevisionKey = "pin", configurationIdentity = ());
    item ruleRead : PlanningInputReadKey = new PlanningInputReadKey(
        exchange = new EvidenceExchange(invocationId = "invocation", requestId = "rule-read"),
        caller = engineer, planningRequestId = "plan-1", kind = PlanningInputReadKind::resolvedRules,
        revisionKey = "revision", pinnedRevisionKey = "pin", configurationIdentity = "configuration");

    item revisionWithoutKey : PlanningInputReadKey = new PlanningInputReadKey(
        exchange = new EvidenceExchange(invocationId = "invocation", requestId = "revision-read"),
        caller = engineer, planningRequestId = "plan-1", kind = PlanningInputReadKind::requestedRevision,
        revisionKey = (), pinnedRevisionKey = (), configurationIdentity = ());
    item legacyRead : PlanningInputReadKey = new PlanningInputReadKey(
        exchange = new EvidenceExchange(invocationId = "invocation", requestId = "legacy-read"),
        caller = engineer, planningRequestId = "plan-1", kind = PlanningInputReadKind::durableAcceptedRequest,
        revisionKey = (), pinnedRevisionKey = (), configurationIdentity = ());
    item keylessRevision : PlanningInputReadReceipt = new PlanningInputReadReceipt(
        read = revisionWithoutKey, status = PlanningInputReadStatus::observed, payloadIdentity = "revision-bytes",
        acceptedStateIdentity = (), acceptedPhase = (), establishedPin = "pin", establishedConfiguration = ());

    calc def RecordProof {
        doc /* Scope a current or stale accepted-record observation to its read. */
        in item readKey : PlanningInputReadKey;
        in attribute phase : AcceptedPlanningReadPhase[0..1];
        in attribute pin : String[0..1];
        return item receipt : PlanningInputReadReceipt = new PlanningInputReadReceipt(
            read = readKey, status = PlanningInputReadStatus::observed, payloadIdentity = "record-bytes",
            acceptedStateIdentity = "accepted", acceptedPhase = phase, establishedPin = pin, establishedConfiguration = ());
    }
    item unpinnedCorrection : PlanningInputReadReceipt = RecordProof(legacyRead, AcceptedPlanningReadPhase::awaitingCorrection, ());
    item legacySaveRetry : PlanningInputReadReceipt = RecordProof(legacyRead, AcceptedPlanningReadPhase::awaitingSave, ());
    item currentRecord : PlanningInputReadReceipt = RecordProof(durableRequest, AcceptedPlanningReadPhase::awaitingSave, "pin");
    item oldRecord : PlanningInputReadReceipt = RecordProof(staleRead, AcceptedPlanningReadPhase::awaitingSave, "pin");
    item changedRecordPin : PlanningInputReadReceipt = RecordProof(durableRequest, AcceptedPlanningReadPhase::awaitingSave, "other");
    item noAcceptedPhase : PlanningInputReadReceipt = RecordProof(durableRequest, (), "pin");
    item verifiedMissing : PlanningInputReadReceipt = new PlanningInputReadReceipt(
        read = durableRequest, status = PlanningInputReadStatus::verifiedAbsent, payloadIdentity = (),
        acceptedStateIdentity = (), acceptedPhase = (), establishedPin = (), establishedConfiguration = ());
    item realRules : PlanningInputReadReceipt = new PlanningInputReadReceipt(
        read = ruleRead, status = PlanningInputReadStatus::observed, payloadIdentity = "rule-bytes",
        acceptedStateIdentity = (), acceptedPhase = (), establishedPin = "pin", establishedConfiguration = "configuration");
    item substitutedRules : PlanningInputReadReceipt = new PlanningInputReadReceipt(
        read = ruleRead, status = PlanningInputReadStatus::observed, payloadIdentity = "rule-bytes",
        acceptedStateIdentity = (), acceptedPhase = (), establishedPin = "pin", establishedConfiguration = "another");

    analysis def CheckInputRead {
        doc /* Evidence must match the actual query and verified provider payload. */
        subject system : Syseng;
        in item requested : PlanningInputReadKey;
        in item witness : PlanningInputReadReceipt;
        in attribute provider : Boolean;
        in attribute current : Boolean;
        in attribute payload : String[0..1];
        return attribute matches : Boolean = MatchesPlanningInputRead(requested, witness, provider, current, payload);
    }

    item storeOpen : PlanningSaveEffectState = new PlanningSaveEffectState(expected = expected, storeExchangeOutstanding = true,
        effectUnsettled = true, retainedResult = ());
    item publicationPending : PlanningSaveEffectState = new PlanningSaveEffectState(expected = expected, storeExchangeOutstanding = false,
        effectUnsettled = true, retainedResult = committed.planningResult);
    item wrongRetainedReceipt : PlanningSaveEffectState = new PlanningSaveEffectState(expected = expected, storeExchangeOutstanding = false,
        effectUnsettled = true, retainedResult = wrongScopeReceipt.planningResult);
    item failedRetained : PlanningSaveEffectState = new PlanningSaveEffectState(expected = expected, storeExchangeOutstanding = false,
        effectUnsettled = true, retainedResult = failed.planningResult);
    item changedPinFence : PlanningSaveEffectState = new PlanningSaveEffectState(expected = changedPin, storeExchangeOutstanding = false,
        effectUnsettled = true, retainedResult = changedPinCommit.planningResult);
    item settled : PlanningSaveEffectState = new PlanningSaveEffectState(expected = expected, storeExchangeOutstanding = false,
        effectUnsettled = false, retainedResult = committed.planningResult);

    calc def CheckpointFor {
        doc /* Hold the same encoded work while changing its proof envelope. */
        in item exchange : PlanningSaveExchange;
        in item queued : TrustedPlanningRetryRequest[*] ordered;
        in item dispatches : RecordedQueuedPlanningDispatch[*] ordered;
        return item checkpoint : PlanningSaveCheckpoint = new PlanningSaveCheckpoint(
            original = exchange, checkpointIdentity = "current-context", previousCheckpointIdentity = (),
            ownerContextBase64 = "eA==", queued = queued, queuedDispatches = dispatches);
    }
    item currentCheckpoint : PlanningSaveCheckpoint = CheckpointFor(expected, (), ());
    item foreignCheckpoint : PlanningSaveCheckpoint = CheckpointFor(wrongScope, (), ());
    item retryA : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(invocationId = "A",
        requestIdentity = "plan-1", authenticatedCaller = "engineer", boundToOwner = true);
    item retryB : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(invocationId = "B",
        requestIdentity = "plan-1", authenticatedCaller = "engineer", boundToOwner = true);
    item refusedA : TrustedQueuedPlanningRefusal = new TrustedQueuedPlanningRefusal(invocationId = "A",
        requestIdentity = "plan-1", recipient = "engineer");
    item refusedB : TrustedQueuedPlanningRefusal = new TrustedQueuedPlanningRefusal(invocationId = "B",
        requestIdentity = "plan-1", recipient = "engineer");
    item refusedWrongRecipient : TrustedQueuedPlanningRefusal = new TrustedQueuedPlanningRefusal(invocationId = "B",
        requestIdentity = "plan-1", recipient = "other");
    item correctionRequest : ContinuePlanning = new ContinuePlanning(requestId = "plan-1", corrections = (
        new ScenarioSelectionCorrection(unresolvedSelection = "old", replacementSelection = "review")));
    item savedDispatchA : RecordedQueuedPlanningDispatch = new RecordedQueuedPlanningDispatch(
        invocationId = "A", caller = engineer, request = correctionRequest);
    item savedDispatchB : RecordedQueuedPlanningDispatch = new RecordedQueuedPlanningDispatch(
        invocationId = "B", caller = engineer, request = correctionRequest);
    item wrongRoleDispatchB : RecordedQueuedPlanningDispatch = new RecordedQueuedPlanningDispatch(
        invocationId = "B", caller = agentRole, request = correctionRequest);
    item queuedCheckpoint : PlanningSaveCheckpoint = CheckpointFor(expected, (retryA, retryB), (savedDispatchA, savedDispatchB));
    item missingDispatch : PlanningSaveCheckpoint = CheckpointFor(expected, (retryA, retryB), (savedDispatchA));
    item wrongDispatchScope : PlanningSaveCheckpoint = CheckpointFor(expected, (retryA, retryB), (savedDispatchA, wrongRoleDispatchB));

    calc def DurableApplication {
        doc /* Vary durable queue outcomes while keeping the saved effect fixed. */
        in item pending : TrustedPlanningRetryRequest[*] ordered;
        in item refused : TrustedQueuedPlanningRefusal[*] ordered;
        return item applied : PlanningSaveApplicationReceipt = new PlanningSaveApplicationReceipt(
            original = expected, storeReceiptId = "receipt-1", checkpointIdentity = "current-context",
            acceptedStateIdentity = "accepted-record", queueDispositionIdentity = "durable-queue",
            pendingRetries = pending, refusedRetries = refused);
    }
    item appliedClosure : PlanningSaveApplicationReceipt = DurableApplication((), ());
    item refusedAll : PlanningSaveApplicationReceipt = DurableApplication((), (refusedA, refusedB));
    item refusedOnlyFirst : PlanningSaveApplicationReceipt = DurableApplication((), (refusedA));
    item refusedOutOfOrder : PlanningSaveApplicationReceipt = DurableApplication((), (refusedB, refusedA));
    item refusedOther : PlanningSaveApplicationReceipt = DurableApplication((), (refusedA, refusedWrongRecipient));
    item retainedQueue : PlanningSaveApplicationReceipt = DurableApplication((retryA, retryB), ());
    item retainedOnlyFirst : PlanningSaveApplicationReceipt = DurableApplication((retryA), ());

    analysis def CheckRestoration {
        doc /* Correlate the persisted exact owner context and current fence. */
        subject system : Syseng;
        in item current : PlanningSaveEffectState;
        in item checkpoint : PlanningSaveCheckpoint;
        in attribute verifiedContext : String;
        in attribute verifiedPayload : String;
        in attribute soleOwner : Boolean;
        in attribute decodedPin : String;
        item decoded : RecordedPlanningSaveContext = new RecordedPlanningSaveContext(
            admission = admitted.admission, order = PlanningOrderDisposition::inspectAndBuild,
            work = new TrustedPlanningWorkSelection(route = CallRoute::fresh, accepted = (),
                requestedRevision = "revision", pin = decodedPin, revision = (), selections = ("review"),
                unresolved = (), rules = (), blocker = (), proposed = planReply,
                candidateForEffect = savedPlan, saveIntent = admittedSave),
            priorAccepted = (), priorIdentity = (), priorPin = (), consumed = ("invocation"), queued = checkpoint.queued);
        return attribute allowed : Boolean = RestorePlanningSaveOwner(current,
            new PlanningSaveCheckpointObservation(checkpoint = checkpoint, verifiedContextIdentity = verifiedContext,
                verifiedPayloadIdentity = verifiedPayload, soleOwnerVerified = soleOwner), decoded)->notEmpty();
    }

    analysis def CheckColdReadmission {
        doc /* A verified queue admission consumes the exact saved role and
               typed continuation only after the previous effect settles. */
        subject system : Syseng;
        in item nextCaller : AuthenticatedCaller;
        in attribute replacement : String;
        in attribute verified : Boolean;
        in attribute prior : PlanningRequestEffectAuthority;
        item freshExchange : EvidenceExchange = new EvidenceExchange(invocationId = "A", requestId = "fresh-admission");
        item resumed : PlanningAdmissionEnvelope = new PlanningAdmissionEnvelope(
            proof = new PlanningAdmissionProof(exchange = freshExchange, caller = nextCaller,
                ownerIdentity = "owner", requestIdentity = "plan-1"),
            admission = new TrustedPlanningContinuation(invocationId = "A", requestIdentity = "plan-1",
                authenticatedCaller = nextCaller.principalId, admittedToOwner = true,
                priorEffects = prior, invocationAuthority = PlanningInvocationAuthority::unused,
                observations = admitted.admission.observations, recoveredAccepted = (), recoveredStateIdentity = (),
                requestId = "plan-1", corrections = (new ScenarioSelectionCorrection(
                    unresolvedSelection = "old", replacementSelection = replacement))));
        return attribute allowed : Boolean = ReadmitOriginalPlanningDispatch(savedDispatchA, resumed, freshExchange, "owner", verified);
    }

    analysis def CheckDurableApplication {
        doc /* Acknowledgement cannot establish publication or application on its own. */
        subject system : Syseng;
        in item current : PlanningSaveEffectState;
        in item application : PlanningSaveApplicationReceipt[0..1];
        in item publication : PlanningReplyPublicationEvidence[0..1];
        in item checkpoint : PlanningSaveCheckpoint;
        in attribute observedCheckpoint : String[0..1];
        in attribute accepted : String[0..1];
        in attribute queue : String[0..1];
        ref outcome : TrustedPlanningOutcomeObserved =
            if current.retainedResult.disposition == PlanningStoreDisposition::notCommitted ?
                PlanningSaveEffectForOwner(current, admittedSave, failed,
                    true, "pinned-revision", failedReply, "accepted-record", verified, publication)
            else PlanningSaveEffectForOwner(current, admittedSave, committed,
                true, "pinned-revision", planReply, "accepted-record", (), publication);
        return attribute allowed : Boolean = MayReleasePlanningSaveFence(current, checkpoint, application,
            outcome, observedCheckpoint, accepted, queue);
    }

    analysis def CheckStoreFence {
        doc /* Distinguish freshly accepted store responses from retained evidence. */
        subject system : Syseng;
        in item current : PlanningSaveEffectState;
        in attribute retained : Boolean;
        in attribute authority : Boolean;
        return attribute matches : Boolean =
            if retained ? MatchRetainedPlanningStoreResult(current, committed.planningResult, authority)
            else if RetirePlanningStoreExchange(current, committed, authority, false, ()).retainedResult->isEmpty() ? false
            else current.retainedResult->isEmpty();
    }

    item recoveryRead : PlanningSaveRead = new PlanningSaveRead(
        exchange = new EvidenceExchange(invocationId = "recovery", requestId = "read-1"), original = expected);
    item staleRecoveryRead : PlanningSaveRead = new PlanningSaveRead(
        exchange = new EvidenceExchange(invocationId = "recovery", requestId = "read-0"), original = expected);
    item reusedExchange : PlanningSaveRead = new PlanningSaveRead(exchange = expected.exchange, original = expected);

    analysis def CheckReconciliation {
        doc /* Retire the original write, attempt a read and observe the fence
               and resulting immutable receipt slot. */
        subject system : Syseng;
        in item current : PlanningSaveEffectState;
        in item initial : StoreReceipt[0..1];
        in attribute expired : Boolean;
        in item pending : PlanningSaveRead[0..1];
        in item echoed : PlanningSaveRead;
        in item original : StoreReceipt[0..1];
        in attribute provider : Boolean;
        in item initialDiagnostic : PlanningDiagnosticVerification[0..1];
        in item readDiagnostic : PlanningDiagnosticVerification[0..1];
        ref afterWrite : PlanningSaveEffectState = RetirePlanningStoreExchange(current, initial, true, expired, initialDiagnostic);
        ref afterRead : PlanningSaveEffectState = ReconcilePlanningStoreResult(afterWrite, pending,
            new PlanningSaveReadReceipt(query = echoed, originalReceipt = original), provider, readDiagnostic);
        ref ownerEvent : TrustedPlanningOutcomeObserved = PlanningSaveEffectForOwner(afterRead, admittedSave, original, provider,
            "pinned-revision", failedReply, "open", readDiagnostic, ());
        return attribute observation : String =
            if afterRead.storeExchangeOutstanding ? "outstanding"
            else if not afterRead.effectUnsettled ? "settled"
            else if afterRead.retainedResult->isEmpty() ? "fenced"
            else if afterRead.retainedResult.disposition == PlanningStoreDisposition::committed ? "committed"
            else if afterRead.retainedResult.disposition == PlanningStoreDisposition::notCommitted and
                ownerEvent.evidence.observation == PlanningEffectObservation::failedSaveConfirmed ? "failedSaveConfirmed"
            else "invalid";
    }

    analysis def CheckReceipt {
        doc /* Observe what the trusted gateway can establish from one effect. */
        subject system : Syseng;
        in item seen : StoreReceipt[0..1];
        in attribute authority : Boolean;
        in attribute unsettled : Boolean;
        in item text : PlanningDiagnosticVerification[0..1];
        in item publication : PlanningReplyPublicationEvidence[0..1];
        return attribute disposition : PlanningSaveEvidenceDisposition =
            VerifiedPlanningSaveDisposition(expected, seen, authority, unsettled, text, publication);
    }
}
