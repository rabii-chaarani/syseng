package SysengUC02TrustedEvaluation {
    private import SequenceFunctions::*;
    private import SysengUC02TrustedOwner::TrustedPlanningMemory;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02TrustedEvents::*;
    private import SysengUC02TrustedWork::ChooseTrustedPlanningWork;
    private import SysengUC02TrustedSettlement::PlanningSettlement;
    private import SysengUC02TrustedSelection::TrustedPlanningWorkSelection;

    abstract state def TrustedPlanningEvaluation :> TrustedPlanningMemory {
        doc /* The existing receiver evaluates trusted submissions separately
               from the legacy modeled-event controls. Only an admitted
               trusted call can select governed work. */
        ref item trustedCall : TrustedPlanningAdmission[0..1];
        item selectedWork : TrustedPlanningWorkSelection[0..1];
        attribute trustedOrder : PlanningOrderDisposition = PlanningOrderDisposition::operationError;
        attribute trustedSettlement : PlanningSettlement = PlanningSettlement::preserveAccepted;
        item latestOperationError : TrustedPlanningOperationError[0..1];

        state evaluatingTrusted {
            entry action evaluate {
                first start;
                then action orderWork : ChooseTrustedPlanningWork {
                    in item :>> call = trustedCall;
                    in item :>> accepted = lastAccepted;
                    in attribute :>> acceptedIdentity = TrustedPlanningEvaluation::acceptedIdentity;
                    in attribute :>> acceptedPin = TrustedPlanningEvaluation::acceptedPin;
                    in attribute :>> consumed = consumedInvocations;
                }
                then action retainOrder {
                    assign latestReply := ();
                    assign trustedSettlement := PlanningSettlement::preserveAccepted;
                    assign selectedWork := orderWork.selectedWork;
                    assign trustedOrder := orderWork.disposition;
                    assign consumedInvocations := orderWork.heldInvocations;
                    assign latestOperationError := if trustedOrder == PlanningOrderDisposition::operationError and
                        trustedCall.admittedToOwner ? new TrustedPlanningOperationError(invocationId = trustedCall.invocationId,
                            recipient = trustedCall.authenticatedCaller, requestIdentity = trustedCall.requestIdentity) else ();
                    if trustedOrder != PlanningOrderDisposition::operationError and lastAccepted->isEmpty() and
                       trustedCall.recoveredAccepted->notEmpty() {
                        assign lastAccepted := trustedCall.recoveredAccepted;
                        assign acceptedIdentity := trustedCall.recoveredStateIdentity;
                        assign acceptedPin := trustedCall.observations.durable.pinnedRevisionKey;
                    }
                }
                then done;
            }
        }

    }
}
