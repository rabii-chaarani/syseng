package UC02TrustedLifecycleControl {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02Lifecycle::UC02RequestLifecycle;
    private import SysengPlanningTypes::*;
    private import SysengUC02TrustedEvents::*;
    private import SysengUC02TrustedSettlement::*;
    private import SysengUC02TrustedRetryQueue::TrustedPlanningRetryRequest;
    private import SysengUC02Observations::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import UC02EvidenceOrderControl::*;
    private import UC02SettlementControl::*;

    part receiver { exhibit state life : UC02RequestLifecycle; }
    part cold { exhibit state life : UC02RequestLifecycle; }
    part wrongScope { exhibit state life : UC02RequestLifecycle; }
    item verifiedTask : ImplementationTask = new ImplementationTask(sourceElement = "scenario", prerequisites = (),
        observableOutcome = "established by the pinned revision", actions = (), components = (), interfaces = (),
        verificationCases = (), gapNotes = ());
    item runnableRevision : PlanningRevision = new PlanningRevision(revisionKey = "revision", scenarioNames = ("scenario"),
        declaredLinks = (), indeterminateOrderFor = (), tasksByIdentity = (verifiedTask));
    item runnable : PlanningRevisionObservation = new PlanningRevisionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, requestedKey = "revision",
        pinnedKey = "immutable", revision = runnableRevision);
    item ready : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = (), revision = runnable, configuration = nonempty, resolution = resolved);
    item fresh : TrustedPlanningStart = new TrustedPlanningStart(
        invocationId = "one", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true, invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = ready, recoveredAccepted = (), recoveredStateIdentity = (),
        modelRevision = "revision", scenarioSelections = ("scenario"));
    item abortedInputs : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = (), durable = (), revision = (), configuration = (), resolution = ());
    item inputFailure : TrustedPlanningStart = new TrustedPlanningStart(
        invocationId = "aborted", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true,
        invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled, observations = abortedInputs,
        recoveredAccepted = (), recoveredStateIdentity = (), modelRevision = "revision", scenarioSelections = ("scenario"));
    item stale : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
        invocationId = "stale", acceptedStateIdentity = "closed", evidence = returnConfirmed);
    item uncertainResult : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
        invocationId = "one", acceptedStateIdentity = "closed", evidence = uncertain);
    item live : ScopedPlanningObservation = new ScopedPlanningObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = openRecord, acceptedStateIdentity = "open", pending = CallRoute::saveRetry, pinnedRevisionKey = "immutable");
    item missing : ScopedPlanningObservation = new ScopedPlanningObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true,
        record = (), pending = CallRoute::refused, pinnedRevisionKey = ());
    item retryInputs : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = live, durable = missing, revision = (), configuration = (), resolution = ());
    item replay : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "one", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true, invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = retryInputs, recoveredAccepted = (), recoveredStateIdentity = (), requestId = "q", corrections = ());
    item retry : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "two", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true, invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = retryInputs, recoveredAccepted = (), recoveredStateIdentity = (), requestId = "q", corrections = ());
    item confirmed : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
        invocationId = "two", acceptedStateIdentity = "closed", evidence = returnConfirmed);

    item durableInputs : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = missing, durable = live, revision = (), configuration = (), resolution = ());
    item foreignLive : ScopedPlanningObservation = new ScopedPlanningObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = false,
        record = (), pending = CallRoute::refused, pinnedRevisionKey = ());
    item foreignInputs : PlanningWorkflowObservations = new PlanningWorkflowObservations(
        live = foreignLive, durable = live, revision = (), configuration = (), resolution = ());
    item forgedRecovery : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "forged", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true, invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = durableInputs, recoveredAccepted = returned, recoveredStateIdentity = "open", requestId = "q", corrections = ());
    item verifiedRecovery : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "cold", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true, invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = durableInputs, recoveredAccepted = saveBlocker, recoveredStateIdentity = "open", requestId = "q", corrections = ());
    item unscopedRecovery : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "foreign", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true, invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = foreignInputs, recoveredAccepted = saveBlocker, recoveredStateIdentity = "open", requestId = "q", corrections = ());

    item substitutedRecord : RequestEvidence = new RequestEvidence(requestId = "q", callerId = "owner",
        modelRevision = "pin", scenarioSelections = ("scenario"), unresolvedSelections = (), closed = false,
        plan = otherPlan, rulesUsed = ());
    item substitutedSave : PlanningCallResult = new PlanningCallResult(recipient = "owner", requestId = "q",
        outcome = "saveBlocker", details = ("store failed"), returnedPlan = (), record = substitutedRecord,
        pending = CallRoute::saveRetry);
    item substitutedRecovery : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "substituted", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true, invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = durableInputs, recoveredAccepted = substitutedSave, recoveredStateIdentity = "open",
        requestId = "q", corrections = ());
    item recoveredUsed : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "two", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true,
        invocationAuthority = PlanningInvocationAuthority::alreadyUsed, priorEffects = PlanningRequestEffectAuthority::settled, observations = durableInputs,
        recoveredAccepted = saveBlocker, recoveredStateIdentity = "open", requestId = "q", corrections = ());
    item recoveredPending : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "pending", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true,
        invocationAuthority = PlanningInvocationAuthority::effectUnresolved, priorEffects = PlanningRequestEffectAuthority::settled, observations = durableInputs,
        recoveredAccepted = saveBlocker, recoveredStateIdentity = "open", requestId = "q", corrections = ());
    item differentInvocationDuringPendingEffect : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "new-during-pending", requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true,
        invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::unresolved,
        observations = durableInputs, recoveredAccepted = saveBlocker, recoveredStateIdentity = "open",
        requestId = "q", corrections = ());
    item coldFailedAgain : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
        invocationId = "cold", acceptedStateIdentity = "cold-open", evidence = failureConfirmed);
    item coldConfirmed : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
        invocationId = "cold-next", acceptedStateIdentity = "closed", evidence = returnConfirmed);
    item betweenEffects : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(
        invocationId = "between", requestIdentity = "q", authenticatedCaller = "owner", boundToOwner = true);
    item coldQueuedRetry : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(
        invocationId = "cold-next", requestIdentity = "q", authenticatedCaller = "owner", boundToOwner = true);
    item competingRetry : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(
        invocationId = "competing", requestIdentity = "q", authenticatedCaller = "owner", boundToOwner = true);
    item afterWinningClosure : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(
        invocationId = "after-winning", requestIdentity = "q", authenticatedCaller = "owner", boundToOwner = true);
    item rejectedForeignCall : TrustedPlanningContinuation = new TrustedPlanningContinuation(
        invocationId = "foreign-closed", requestIdentity = "elsewhere", authenticatedCaller = "other", admittedToOwner = true,
        invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled,
        observations = retryInputs, recoveredAccepted = (), recoveredStateIdentity = (), requestId = "elsewhere", corrections = ());
    item submitAfterForeignRejection : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(
        invocationId = "after-foreign", requestIdentity = "q", authenticatedCaller = "owner", boundToOwner = true);
    item secondDuringReconcile : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(
        invocationId = "reconciling", requestIdentity = "q", authenticatedCaller = "owner", boundToOwner = true);

    calc def BuildInspectedReceipt {
        doc /* Echo the exact provisional record and candidate of this call. */
        in item proposed : RequestEvidence;
        in item plan : ImplementationPlan;
        in attribute closed : Boolean;
        return item reply : PlanningCallResult = new PlanningCallResult(
            recipient = proposed.callerId, requestId = proposed.requestId, outcome = if closed ? "plan" else "saveBlocker",
            details = if closed ? () else ("store failed"), returnedPlan = if closed ? plan else (),
            pending = if closed ? CallRoute::refused else CallRoute::saveRetry,
            record = new RequestEvidence(requestId = proposed.requestId, callerId = proposed.callerId,
                modelRevision = proposed.modelRevision, scenarioSelections = proposed.scenarioSelections,
                unresolvedSelections = proposed.unresolvedSelections, rulesUsed = proposed.rulesUsed, plan = plan, closed = closed));
    }

    calc def LiveRetry {
        doc /* Bind the new admission to the accepted live record. */
        in attribute invocation : String;
        in item accepted : RequestEvidence;
        in attribute identity : String;
        in attribute pin : String;
        return item call : TrustedPlanningContinuation = new TrustedPlanningContinuation(
            invocationId = invocation, requestIdentity = "q", authenticatedCaller = "owner", admittedToOwner = true,
            invocationAuthority = PlanningInvocationAuthority::unused, priorEffects = PlanningRequestEffectAuthority::settled, requestId = "q", corrections = (),
            recoveredAccepted = (), recoveredStateIdentity = (),
            observations = new PlanningWorkflowObservations(durable = missing, revision = (), configuration = (), resolution = (),
                live = new ScopedPlanningObservation(status = AcquisitionStatus::established, boundToAdmittedCall = true,
                    record = accepted, acceptedStateIdentity = identity, pending = CallRoute::saveRetry, pinnedRevisionKey = pin)));
    }

    action drive {
        out attribute freshUsesVerifiedWork : Boolean = false;
        out attribute conflictingLivePinRejected : Boolean = false;
        out attribute conflictingLiveViewRejected : Boolean = false;
        out attribute retryUsesOnlyRetainedWork : Boolean = false;
        out attribute staleLeftStateUnbound : Boolean = false;
        out attribute uncertaintyLeftStateUnbound : Boolean = false;
        out attribute mismatchedInitialCandidateRejected : Boolean = false;
        out attribute failureKeptCandidate : Boolean = false;
        out attribute replayKeptCandidate : Boolean = false;
        out attribute confirmedClosure : Boolean = false;
        out attribute forgedRecoveryRejected : Boolean = false;
        out attribute unscopedRecoveryRejected : Boolean = false;
        out attribute verifiedRecoveryInstalled : Boolean = false;
        out attribute retriesHeldBetweenEffects : Boolean = false;
        out attribute remainingRetriesRefusedAfterRecovery : Boolean = false;
        out attribute queuedRetryWaitsForCurrentEvidence : Boolean = false;
        out attribute queuedRetryRunsAfterConfirmedFailure : Boolean = false;
        out attribute recoveredClosure : Boolean = false;
        out attribute substitutedCandidateRejected : Boolean = false;
        out attribute changedRetryRecordRejected : Boolean = false;
        out attribute inputAbortReported : Boolean = false;
        out attribute stableOpenOwnerQueuesAfterForeignCall : Boolean = false;
        out attribute stableOwnerSurvivesRejectedForeignCall : Boolean = false;
        out attribute competingRetryHeld : Boolean = false;
        out attribute competingRetriesRefusedAfterClosure : Boolean = false;
        out attribute coldReplayRejected : Boolean = false;
        out attribute coldDifferentInvocationRejected : Boolean = false;
        out attribute coldUncertainEffectRejected : Boolean = false;
        first start;
        then send inputFailure to receiver;
        then accept after 1 [SI::s];
        then action { assign inputAbortReported := receiver.life.latestOperationError.invocationId == "aborted" and
            receiver.life.latestOperationError.recipient == "owner" and receiver.life.latestOperationError.requestIdentity == "q" and
            receiver.life.latestReply->isEmpty() and receiver.life.lastAccepted->isEmpty(); }
        then send fresh to receiver;
        then accept after 1 [SI::s];
        then action { assign freshUsesVerifiedWork := receiver.life.selectedWork.revision == runnable.revision and
            receiver.life.selectedWork.pin == runnable.pinnedKey and
            receiver.life.selectedWork.selections == ("scenario") and
            receiver.life.selectedWork.unresolved->isEmpty() and receiver.life.selectedWork.rules == resolved.rules and
            receiver.life.selectedWork.proposed.record.rulesUsed == resolved.rules and
            receiver.life.selectedWork.saveIntent.invocationId == "one" and
            receiver.life.selectedWork.saveIntent.record == receiver.life.selectedWork.proposed.record and
            receiver.life.selectedWork.saveIntent.candidate == receiver.life.selectedWork.candidateForEffect and
            receiver.life.selectedWork.candidateForEffect.tasks.sourceElement == "scenario" and
            receiver.life.selectedWork.candidateForEffect.tasks.observableOutcome == "established by the pinned revision"; }
        then send stale to receiver;
        then accept after 1 [SI::s];
        then action { assign staleLeftStateUnbound := receiver.life.lastAccepted->isEmpty(); }
        then send uncertainResult to receiver;
        then accept after 1 [SI::s];
        then send retry to receiver;
        then accept after 1 [SI::s];
        then action { assign uncertaintyLeftStateUnbound := receiver.life.lastAccepted->isEmpty(); }
        then action substituteCandidate {
            out item notice : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = "one", acceptedStateIdentity = "wrong",
                evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true,
                    observation = PlanningEffectObservation::failedSaveConfirmed, reportableBlocker = establishedStoreBlocker,
                    reply = BuildInspectedReceipt(receiver.life.selectedWork.proposed.record, otherPlan, false)));
        }
        then send substituteCandidate.notice to receiver;
        then accept after 1 [SI::s];
        then action { assign mismatchedInitialCandidateRejected := receiver.life.lastAccepted->isEmpty() and
            receiver.life.trustedSettlement == PlanningSettlement::effectUnresolved; }
        then action exactFailure {
            out item notice : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = "one", acceptedStateIdentity = "open",
                evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true,
                    observation = PlanningEffectObservation::failedSaveConfirmed, reportableBlocker = establishedStoreBlocker,
                    reply = BuildInspectedReceipt(receiver.life.selectedWork.proposed.record,
                        receiver.life.selectedWork.candidateForEffect, false)));
        }
        then send exactFailure.notice to receiver;
        then accept after 1 [SI::s];
        then action { assign failureKeptCandidate := receiver.life.lastAccepted.pending == CallRoute::saveRetry and
            receiver.life.lastAccepted.record.plan->notEmpty() and not receiver.life.lastAccepted.record.closed; }
        then action conflictingLiveView {
            item modified : PlanningCallResult;
            out item retryCall : TrustedPlanningContinuation;
            assign modified := BuildInspectedReceipt(receiver.life.lastAccepted.record, otherPlan, false);
            assign retryCall := LiveRetry("conflicting", modified.record, "open", "immutable");
        }
        then send conflictingLiveView.retryCall to receiver;
        then accept after 1 [SI::s];
        then action { assign conflictingLiveViewRejected := receiver.life.latestOperationError->notEmpty() and
            receiver.life.latestOperationError.invocationId == "conflicting" and
            receiver.life.lastAccepted.record.plan != otherPlan; }
        then action wrongLivePin {
            out item retryCall : TrustedPlanningContinuation = LiveRetry(
                "pin-conflict", receiver.life.lastAccepted.record, "open", "different-pin");
        }
        then send wrongLivePin.retryCall to receiver;
        then accept after 1 [SI::s];
        then action { assign conflictingLivePinRejected := receiver.life.latestOperationError->notEmpty() and
            receiver.life.latestOperationError.invocationId == "pin-conflict" and receiver.life.acceptedPin == "immutable"; }
        then action serialCalls {
            out item replayCall : TrustedPlanningContinuation = LiveRetry("one", receiver.life.lastAccepted.record, "open", "immutable");
            out item retryCall : TrustedPlanningContinuation = LiveRetry("two", receiver.life.lastAccepted.record, "open", "immutable");
        }
        then send serialCalls.replayCall to receiver;
        then accept after 1 [SI::s];
        then action { assign replayKeptCandidate := receiver.life.acceptedIdentity == "open" and
            receiver.life.lastAccepted.pending == CallRoute::saveRetry; }
        then send serialCalls.retryCall to receiver;
        then send competingRetry to receiver;
        then accept after 1 [SI::s];
        then action { assign retryUsesOnlyRetainedWork := receiver.life.selectedWork.accepted == receiver.life.lastAccepted.record and
            receiver.life.selectedWork.candidateForEffect == receiver.life.lastAccepted.record.plan and
            receiver.life.selectedWork.saveIntent.invocationId == "two" and
            receiver.life.selectedWork.saveIntent.record == receiver.life.lastAccepted.record and
            receiver.life.selectedWork.revision->isEmpty() and receiver.life.selectedWork.selections->isEmpty() and
            receiver.life.selectedWork.rules->isEmpty(); }
        then action { assign competingRetryHeld := receiver.life.queuedRetries.invocationId == "competing" and
            receiver.life.trustedCall.invocationId == "two" and receiver.life.latestReply->isEmpty(); }
        then action changeRetryRecord {
            item modified : PlanningCallResult;
            out item notice : TrustedPlanningOutcomeObserved;
            assign modified := BuildInspectedReceipt(receiver.life.selectedWork.accepted, receiver.life.selectedWork.candidateForEffect, true);
            assign modified.record.modelRevision := "different";
            assign modified.record.scenarioSelections := ("surprise");
            assign notice := new TrustedPlanningOutcomeObserved(invocationId = "two", acceptedStateIdentity = "changed",
                evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true,
                    observation = PlanningEffectObservation::savedAndReturnedConfirmed, reply = modified));
        }
        then send changeRetryRecord.notice to receiver;
        then accept after 1 [SI::s];
        then action { assign changedRetryRecordRejected := receiver.life.acceptedIdentity == "open" and
            receiver.life.lastAccepted.record.modelRevision == "revision" and not receiver.life.lastAccepted.record.closed and
            receiver.life.trustedSettlement == PlanningSettlement::effectUnresolved; }
        then send secondDuringReconcile to receiver;
        then action exactClosure {
            out item notice : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = "two", acceptedStateIdentity = "closed",
                evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true,
                    observation = PlanningEffectObservation::savedAndReturnedConfirmed,
                    reply = BuildInspectedReceipt(receiver.life.selectedWork.accepted,
                        receiver.life.selectedWork.candidateForEffect, true)));
        }
        then send exactClosure.notice to receiver;
        then send afterWinningClosure to receiver;
        then accept after 1 [SI::s];
        then action { assign confirmedClosure := receiver.life.acceptedIdentity == "closed" and
            receiver.life.lastAccepted.record.closed and receiver.life.latestReply.returnedPlan->notEmpty(); }
        then action { assign competingRetriesRefusedAfterClosure := receiver.life.queuedRetries->isEmpty() and
            receiver.life.queuedRefusals.invocationId == ("competing", "reconciling", "after-winning") and
            receiver.life.queuedRefusals.recipient == ("owner", "owner", "owner") and
            receiver.life.queuedRefusals.requestIdentity == ("q", "q", "q") and
            receiver.life.trustedCall.invocationId == "two"; }
        then send rejectedForeignCall to receiver;
        then accept after 1 [SI::s];
        then send submitAfterForeignRejection to receiver;
        then accept after 1 [SI::s];
        then action { assign stableOwnerSurvivesRejectedForeignCall := receiver.life.lastAccepted.record.closed and
            receiver.life.latestOperationError.invocationId == "foreign-closed" and
            receiver.life.queuedRefusals.invocationId == ("competing", "reconciling", "after-winning", "after-foreign"); }
        then send forgedRecovery to cold;
        then send unscopedRecovery to wrongScope;
        then accept after 1 [SI::s];
        then action {
            assign forgedRecoveryRejected := cold.life.lastAccepted->isEmpty();
            assign unscopedRecoveryRejected := wrongScope.life.lastAccepted->isEmpty();
        }
        then send substitutedRecovery to cold;
        then accept after 1 [SI::s];
        then action { assign substitutedCandidateRejected := cold.life.lastAccepted->isEmpty(); }
        then send recoveredUsed to cold;
        then accept after 1 [SI::s];
        then action { assign coldReplayRejected := cold.life.lastAccepted->isEmpty(); }
        then send recoveredPending to cold;
        then accept after 1 [SI::s];
        then action { assign coldUncertainEffectRejected := cold.life.lastAccepted->isEmpty(); }
        then send differentInvocationDuringPendingEffect to cold;
        then accept after 1 [SI::s];
        then action { assign coldDifferentInvocationRejected := cold.life.lastAccepted->isEmpty() and
            cold.life.latestOperationError.invocationId == "new-during-pending"; }
        then send verifiedRecovery to cold;
        then accept after 1 [SI::s];
        then action { assign verifiedRecoveryInstalled := cold.life.acceptedIdentity == "open" and
            cold.life.lastAccepted.pending == CallRoute::saveRetry and cold.life.lastAccepted.record.plan->notEmpty(); }
        then send coldFailedAgain to cold;
        then accept after 1 [SI::s];
        then send rejectedForeignCall to cold;
        then accept after 1 [SI::s];
        then send coldQueuedRetry to cold;
        then accept after 1 [SI::s];
        then action { assign stableOpenOwnerQueuesAfterForeignCall := cold.life.latestOperationError.invocationId == "foreign-closed" and
            cold.life.lastAccepted.record.callerId == "owner" and cold.life.queuedRetries.invocationId == "cold-next"; }
        then action coldContinuation {
            out item staleProof : TrustedPlanningContinuation = LiveRetry("cold-next", cold.life.lastAccepted.record, "open", "immutable");
            out item currentProof : TrustedPlanningContinuation = LiveRetry("cold-next", cold.life.lastAccepted.record, "cold-open", "immutable");
            out item distinctProof : TrustedPlanningContinuation = LiveRetry("between-admitted", cold.life.lastAccepted.record, "cold-open", "immutable");
        }
        then send coldContinuation.staleProof to cold;
        then accept after 1 [SI::s];
        then action { assign queuedRetryWaitsForCurrentEvidence := cold.life.queuedRetries.invocationId == "cold-next" and
            cold.life.acceptedIdentity == "cold-open" and cold.life.lastAccepted.outcome == "saveBlocker"; }
        then send betweenEffects to cold;
        then send coldContinuation.distinctProof to cold;
        then accept after 1 [SI::s];
        then action { assign retriesHeldBetweenEffects := cold.life.queuedRetries.invocationId ==
            ("cold-next", "between", "between-admitted") and cold.life.lastAccepted.outcome == "saveBlocker"; }
        then send coldContinuation.currentProof to cold;
        then accept after 1 [SI::s];
        then action { assign queuedRetryRunsAfterConfirmedFailure := cold.life.queuedRetries.invocationId ==
            ("between", "between-admitted") and cold.life.trustedCall.invocationId == "cold-next" and cold.life.selectedWork.candidateForEffect == candidate; }
        then send coldConfirmed to cold;
        then accept after 1 [SI::s];
        then action { assign remainingRetriesRefusedAfterRecovery := cold.life.queuedRetries->isEmpty() and
            cold.life.queuedRefusals.invocationId == ("between", "between-admitted") and
            cold.life.queuedRefusals.recipient == ("owner", "owner"); }
        then action { assign recoveredClosure := cold.life.acceptedIdentity == "closed" and
            cold.life.lastAccepted.record.closed and cold.life.latestReply.returnedPlan->notEmpty(); }
        then done;
    }
}
