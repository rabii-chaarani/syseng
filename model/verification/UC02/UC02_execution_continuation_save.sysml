package SysengUC02ContinuationSaveExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengUC02StoreReceipts::*;
    private import SysengRecordsInterface::StoreReceipt;
    private import SysengUC02TrustedSelection::TrustedPlanningSaveIntent;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02TrustedSettlement::PlanningEffectObservation;
    private import SysengUC02SaveOwnerReceipt::PlanningSaveEffectForOwner;
    private import VerificationCases::VerdictKind;

    analysis def CheckRecoveredSaveDisposition {
        doc /* Compare the controlled exact candidate, durable store outcome
               and caller publication against the owner's settled outcome. */
        subject system : Syseng;
        in item fence : PlanningSaveEffectState;
        in item intent : TrustedPlanningSaveIntent;
        in item receipt : StoreReceipt;
        in item reply : PlanningCallResult;
        in attribute identity : String;
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        in item delivered : PlanningReplyPublicationEvidence[0..1];
        in attribute expected : PlanningEffectObservation;
        ref result = PlanningSaveEffectForOwner(fence, intent, receipt, true,
            fence.expected.pinnedRevisionKey, reply, identity, diagnostic, delivered);
        out attribute disposition : PlanningEffectObservation = result.evidence.observation;
        out attribute acceptedIdentity : String[0..1] = result.acceptedStateIdentity;
        return verdict : VerdictKind =
            if disposition != expected ? VerdictKind::fail
            else if expected == PlanningEffectObservation::effectUnestablished ?
                if acceptedIdentity->isEmpty() ? VerdictKind::pass else VerdictKind::fail
            else if acceptedIdentity == identity ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification17 from
        SysengUC02ContinuationVerification::VerifySaveRetryAndEstablishedClosure to CheckRecoveredSaveDisposition;
}
