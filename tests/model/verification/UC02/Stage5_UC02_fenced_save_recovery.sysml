package UC02FencedSaveRecoveryControl {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengUC02Lifecycle::UC02RequestLifecycle;
    private import SysengUC02TrustedEvents::TrustedPlanningOutcomeObserved;
    private import SysengUC02TrustedSettlement::*;
    private import SysengUC02TrustedSaveRecovery::*;
    private import SysengUC02TrustedPlanEquality::SamePlanningPlan;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02Attempt::CallRoute;
    private import UC02TrustedLifecycleControl::*;
    private import UC02SettlementControl::*;

    part original { exhibit state life : UC02RequestLifecycle; }
    part cold { exhibit state life : UC02RequestLifecycle; }

    action driveRecovery {
        out attribute rejectedUnverified : Boolean = false;
        out attribute preservedUnresolved : Boolean = false;
        out attribute acceptedOriginalNonCommit : Boolean = false;
        out attribute retryUsesOriginalCandidate : Boolean = false;
        first start;
        then send fresh to original;
        then accept after 1 [SI::s];
        then action retain {
            out item checkpoint : RecordedPlanningSaveContext = new RecordedPlanningSaveContext(
                admission = original.life.trustedCall, work = original.life.selectedWork,
                order = original.life.trustedOrder, priorAccepted = original.life.lastAccepted,
                priorIdentity = original.life.acceptedIdentity, priorPin = original.life.acceptedPin,
                consumed = original.life.consumedInvocations, queued = original.life.queuedRetries);
        }
        then action evidence {
            out item unverified : RestoreFencedPlanningSave = new RestoreFencedPlanningSave(
                context = retain.checkpoint, verifiedOriginalEffect = false);
            out item restored : RestoreFencedPlanningSave = new RestoreFencedPlanningSave(
                context = retain.checkpoint, verifiedOriginalEffect = true);
            out item preDispatchAbort : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = fresh.invocationId, acceptedStateIdentity = (), evidence = aborted);
            out item settled : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = fresh.invocationId, acceptedStateIdentity = "recovered-open",
                evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true,
                    observation = PlanningEffectObservation::failedSaveConfirmed, reportableBlocker = establishedStoreBlocker,
                    reply = BuildInspectedReceipt(retain.checkpoint.work.saveIntent.record,
                        retain.checkpoint.work.saveIntent.candidate, false)));
        }
        then send evidence.unverified to cold;
        then accept after 1 [SI::s];
        then action { assign rejectedUnverified := cold.life.selectedWork->isEmpty() and cold.life.lastAccepted->isEmpty(); }
        then send evidence.restored to cold;
        then accept after 1 [SI::s];
        then send evidence.preDispatchAbort to cold;
        then accept after 1 [SI::s];
        then action { assign preservedUnresolved := cold.life.lastAccepted->isEmpty() and
            cold.life.latestReply->isEmpty() and cold.life.trustedSettlement == PlanningSettlement::effectUnresolved and
            cold.life.selectedWork.pin == retain.checkpoint.work.pin; }
        then send evidence.settled to cold;
        then accept after 1 [SI::s];
        then send evidence.restored to cold;
        then accept after 1 [SI::s];
        then action { assign acceptedOriginalNonCommit := cold.life.lastAccepted.pending == CallRoute::saveRetry and
            not cold.life.lastAccepted.record.closed and cold.life.latestReply.details == ("store failed") and
            cold.life.latestReply.requestId == fresh.requestIdentity and cold.life.latestReply.recipient == fresh.authenticatedCaller and
            SamePlanningPlan(cold.life.lastAccepted.record.plan, retain.checkpoint.work.saveIntent.candidate); }
        then action authorizeRetry {
            out item followUp : SysengUC02TrustedEvents::TrustedPlanningContinuation = LiveRetry(
                "after-recovery", cold.life.lastAccepted.record, "recovered-open", retain.checkpoint.work.pin);
        }
        then send authorizeRetry.followUp to cold;
        then accept after 1 [SI::s];
        then action { assign retryUsesOriginalCandidate :=
            cold.life.trustedOrder == PlanningOrderDisposition::saveRetainedCandidate and
            cold.life.selectedWork.revision->isEmpty() and
            cold.life.selectedWork.pin == retain.checkpoint.work.pin and
            SamePlanningPlan(cold.life.selectedWork.saveIntent.candidate, retain.checkpoint.work.saveIntent.candidate); }
        then done;
    }

    action driveQueuedRecovery {
        out attribute priorAcceptedAndQueueRestored : Boolean = false;
        out attribute closedWithAttributedRefusal : Boolean = false;
        first start;
        then send fresh to original;
        then accept after 1 [SI::s];
        then action failFirst {
            out item notice : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = fresh.invocationId, acceptedStateIdentity = "prior",
                evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true,
                    observation = PlanningEffectObservation::failedSaveConfirmed, reportableBlocker = establishedStoreBlocker,
                    reply = BuildInspectedReceipt(original.life.selectedWork.saveIntent.record,
                        original.life.selectedWork.saveIntent.candidate, false)));
        }
        then send failFirst.notice to original;
        then accept after 1 [SI::s];
        then action authorizeRetry {
            out item followUp : SysengUC02TrustedEvents::TrustedPlanningContinuation = LiveRetry(
                "before-crash", original.life.lastAccepted.record, "prior", "immutable");
        }
        then send authorizeRetry.followUp to original;
        then accept after 1 [SI::s];
        then send competingRetry to original;
        then accept after 1 [SI::s];
        then action restore {
            out item checkpoint : RestoreFencedPlanningSave = new RestoreFencedPlanningSave(verifiedOriginalEffect = true,
                context = new RecordedPlanningSaveContext(admission = original.life.trustedCall,
                    work = original.life.selectedWork, order = original.life.trustedOrder,
                    priorAccepted = original.life.lastAccepted, priorIdentity = original.life.acceptedIdentity,
                    priorPin = original.life.acceptedPin, consumed = original.life.consumedInvocations,
                    queued = original.life.queuedRetries));
        }
        then send restore.checkpoint to cold;
        then accept after 1 [SI::s];
        then action { assign priorAcceptedAndQueueRestored := cold.life.acceptedIdentity == "prior" and
            cold.life.acceptedPin == "immutable" and cold.life.queuedRetries.invocationId == ("competing") and
            cold.life.lastAccepted.outcome == "saveBlocker" and cold.life.latestReply->isEmpty(); }
        then action commitObserved {
            out item notice : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = "before-crash", acceptedStateIdentity = "closed-after-recovery",
                evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true,
                    observation = PlanningEffectObservation::savedAndReturnedConfirmed,
                    reply = BuildInspectedReceipt(original.life.selectedWork.saveIntent.record,
                        original.life.selectedWork.saveIntent.candidate, true)));
        }
        then send commitObserved.notice to cold;
        then accept after 1 [SI::s];
        then action { assign closedWithAttributedRefusal := cold.life.lastAccepted.record.closed and
            cold.life.acceptedIdentity == "closed-after-recovery" and cold.life.queuedRetries->isEmpty() and
            cold.life.queuedRefusals.invocationId == ("competing") and cold.life.queuedRefusals.requestIdentity == ("q") and
            cold.life.queuedRefusals.recipient == ("owner"); }
        then done;
    }

    action driveLiveAbort {
        out attribute unrelatedNoticesIgnored : Boolean = false;
        out attribute acceptedAbortKeptState : Boolean = false;
        first start;
        then send fresh to original;
        then accept after 1 [SI::s];
        then action signals {
            out item unbound : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = fresh.invocationId, acceptedStateIdentity = (), evidence = wrongInvocation);
            out item wrongOutcome : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = fresh.invocationId, acceptedStateIdentity = (), evidence = refuseConfirmed);
            out item beforeEffect : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
                invocationId = fresh.invocationId, acceptedStateIdentity = (), evidence = aborted);
        }
        then send signals.unbound to original;
        then accept after 1 [SI::s];
        then send signals.wrongOutcome to original;
        then accept after 1 [SI::s];
        then action { assign unrelatedNoticesIgnored := original.life.observedOutcome->isEmpty(); }
        then send signals.beforeEffect to original;
        then accept after 1 [SI::s];
        then action { assign acceptedAbortKeptState := original.life.trustedSettlement == PlanningSettlement::preserveAccepted and
            original.life.observedOutcome.evidence.observation == PlanningEffectObservation::abortedBeforeEffect and
            original.life.lastAccepted->isEmpty() and original.life.latestReply->isEmpty(); }
        then done;
    }
}
