package SysengUC02ContinuationSaveExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengUC02StoreReceipts::*;
    private import SysengRecordsInterface::StoreReceipt;
    private import SysengUC02TrustedSelection::TrustedPlanningSaveIntent;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02TrustedSettlement::PlanningEffectObservation;
    private import SysengUC02TrustedEvents::TrustedPlanningOutcomeObserved;
    private import SysengUC02SaveOwnerReceipt::PlanningSaveEffectForOwner;
    private import VerificationCases::VerdictKind;

    item def ContinuationSaveExample {
        doc /* The exact controlled observations and independent outcome oracle. */
        item fence : PlanningSaveEffectState;
        item intent : TrustedPlanningSaveIntent;
        item receipt : StoreReceipt;
        item reply : PlanningCallResult;
        attribute identity : String;
        item diagnostic : PlanningDiagnosticVerification[0..1];
        item delivered : PlanningReplyPublicationEvidence[0..1];
        attribute expected : PlanningEffectObservation;
    }

    analysis def CheckRecoveredSaveDisposition {
        doc /* Compare the controlled exact candidate, durable store outcome
               and caller publication against the owner's settled outcome. */
        subject system : Syseng;
        in item example : ContinuationSaveExample;
        out attribute disposition : PlanningEffectObservation;
        out attribute acceptedIdentity : String[0..1];
        first start;
        then action observe {
            item result : TrustedPlanningOutcomeObserved;
            assign result := PlanningSaveEffectForOwner(example.fence, example.intent, example.receipt, true,
                example.fence.expected.pinnedRevisionKey, example.reply, example.identity, example.diagnostic, example.delivered);
            assign disposition := result.evidence.observation;
            assign acceptedIdentity := result.acceptedStateIdentity;
        }
        then done;
        return verdict : VerdictKind =
            if disposition != example.expected ? VerdictKind::fail
            else if example.expected == PlanningEffectObservation::effectUnestablished ?
                if acceptedIdentity->isEmpty() ? VerdictKind::pass else VerdictKind::fail
            else if acceptedIdentity == example.identity ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification17 from
        SysengUC02ContinuationVerification::VerifySaveRetryAndEstablishedClosure to CheckRecoveredSaveDisposition;
}
