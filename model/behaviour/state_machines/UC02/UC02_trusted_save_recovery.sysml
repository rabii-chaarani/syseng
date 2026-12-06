package SysengUC02TrustedSaveRecovery {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02TrustedEvents::TrustedPlanningAdmission;
    private import SysengUC02TrustedSelection::TrustedPlanningWorkSelection;
    private import SysengUC02TrustedSettlement::PlanningSettlement;
    private import SysengUC02TrustedTransitions::TrustedPlanningCompletion;
    private import SysengUC02TrustedRetryQueue::TrustedPlanningRetryRequest;

    item def RecordedPlanningSaveContext {
        doc /* Planning records the original admission, precise selected work
               and prior owner state before requesting save dispatch. Restore this
               context only while the corresponding dispatched effect is fenced. */
        item admission : TrustedPlanningAdmission;
        item work : TrustedPlanningWorkSelection;
        attribute order : PlanningOrderDisposition;
        item priorAccepted : PlanningCallResult[0..1];
        attribute priorIdentity : String[0..1];
        attribute priorPin : String[0..1];
        attribute consumed : String[*];
        item queued : TrustedPlanningRetryRequest[*] ordered {
            doc /* Retain the current admitted owner's pending submissions in
                   arrival order as they enter the queue during the effect. */
        }
    }

    item def RestoreFencedPlanningSave {
        doc /* Trusted recovery event for the original effect. Its proof
               identifies its independently verified durable owner context and
               the still-fenced save. It is not an admission to do work. */
        item context : RecordedPlanningSaveContext;
        attribute verifiedOriginalEffect : Boolean;
    }

    calc def MayRestorePlanningSave {
        doc /* Restore only a recorded save selected by the original invocation. */
        in item restoration : RestoreFencedPlanningSave;
        ref context : RecordedPlanningSaveContext = restoration.context;
        return attribute allowed : Boolean =
            if not restoration.verifiedOriginalEffect or context.work.saveIntent->isEmpty() ? false
            else if context.admission.invocationId == "" or not context.admission.admittedToOwner or
                not context.consumed->includes(context.admission.invocationId) ? false
            else if context.order != PlanningOrderDisposition::inspectAndBuild and
                context.order != PlanningOrderDisposition::saveRetainedCandidate ? false
            else context.work.saveIntent.invocationId == context.admission.invocationId and
                context.work.saveIntent.record.requestId == context.admission.requestIdentity and
                context.work.saveIntent.record.callerId == context.admission.authenticatedCaller;
    }

    abstract state def TrustedPlanningRecovery :> TrustedPlanningCompletion {
        doc /* A reconstructed receiver resumes settlement without executing
               the work order or reissuing the original save. */
        transition restoreFencedSave first awaitingSubmission accept restore : RestoreFencedPlanningSave
            if lastAccepted->isEmpty() and MayRestorePlanningSave(restore)
            do action installSaveContext {
                assign trustedCall := restore.context.admission;
                assign selectedWork := restore.context.work;
                assign trustedOrder := restore.context.order;
                assign lastAccepted := restore.context.priorAccepted;
                assign acceptedIdentity := restore.context.priorIdentity;
                assign acceptedPin := restore.context.priorPin;
                assign consumedInvocations := restore.context.consumed;
                assign queuedRetries := restore.context.queued;
                assign latestReply := ();
                assign latestOperationError := ();
                assign trustedSettlement := PlanningSettlement::effectUnresolved;
            } then reconcilingTrustedEffect;
    }
}
