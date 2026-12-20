package SysengWorkflowDispatchInterface {
    private import SysengUC01DraftValidationInterface::*;
    private import ScalarValues::String;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsProposal;
    private import SysengUC01InitialScheduleReadback::UC01FirstNeedsSettlement;
    private import SysengUC01InitialScheduleRecoverySelector::*;
    private import SysengUC01DraftEffectInterface::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC15Interface::AgentAttempt;
    private import SysengModelEvidenceInterface::*;
    private import SysengRepositoryEvidenceInterface::*;
    private import SysengRecordsInterface::*;
    private import SysengUC05SourceBindingInterface::SourceGenerationSelectionReadFailure;
    private import SysengUC09TraceSelectionInterface::TraceRepositoryGraphSelection;
    private import SysengUC10Evidence::VerificationTarget;
    private import SysengVerificationExecutionInterface::RunnerObservation;
    private import SysengUC01EarlySimulationInterface::EarlySimulationCall;
    private import SysengUC01EarlySimulationInterface::EarlySimulationReceipt;
    private import SysengUC02PlanningAdmission::PlanningAdmissionProof;
    private import SysengUC02StoreReceipts::PlanningSettlementProof;
    private import SysengUC02TrustedRetryQueue::*;
    private import SysengUC02SaveCheckpoint::PlanningSaveCheckpointObservation;

    item def WorkflowDispatch {
        doc /* A typed call bound to the authenticated caller and, for agent
               work, to the independently matched attempt. The broker
               assigns an invocation ID for its provider exchanges. */
        attribute invocationId : String;
        item caller : AuthenticatedCaller;
        item attempt : AgentAttempt[0..1];
        item request : WorkflowCall;
        item modelEvidenceSelection : BoundModelSelection[0..1] {
            doc /* Model entry and scope resolved for this call and caller.
                   Absent when unavailable or unnecessary. */
        }
        item designReviewReadFailure : ModelSelectionReadFailure[0..1] {
            doc /* Matching observed read failure returned by the provider
                   for UC07 selection under the authenticated engineer's
                   scope. Present only when a bound selection is absent. */
        }
        item sourceGenerationSelectionReadFailure : SourceGenerationSelectionReadFailure[0..1] {
            doc /* For UC05 source generation only. The trusted dispatch
                   carries either the bound selection or this gateway receipt.
                   Artifact Generation checks that the exchange names this
                   invocation and has a request ID, the observation belongs to
                   the admitted caller's project and has a snapshot and reason,
                   and the entry matches the admitted canonical entry. A
                   verified failure supplies the unusable-model fact. */
        }
        item repositoryEvidenceScope : EvidenceScope[0..1] {
            doc /* Repository scope independently resolved for this call and
                   caller. Absent when unavailable or unnecessary. */
        }
        item traceRepositoryGraph : TraceRepositoryGraphSelection[0..1] {
            doc /* For UC09, the independent graph resolution receipt for
                   repositoryEvidenceScope. It carries a nonempty generation
                   or explicitly records verified unavailability. */
        }
    }

    enum def EffectKind {
        doc /* Kinds of effects routed through the gateway. */
        enum publishReply;
        enum accessSource;
        enum applyArtifact;
        enum launchCheck;
        enum updateProject;
    }

    item def StagedEffect {
        doc /* A proposal from a workflow for an identified effect and target.
               The gateway resolves the approved tool and step and checks
               current conditions before publishing or committing an effect. */
        attribute effectId : String;
        attribute kind : EffectKind;
        attribute target : String;
        item firstNeedsProposal : UC01FirstNeedsProposal[0..1] default = () {
            doc /* Exclusive updateProject mode from the selected Design
                   Control interview occurrence. Other effect bindings and
                   owner-supplied records mutations are absent. The kind is
                   updateProject, the effect IDs agree, and the target
                   resolves to the admitted project. Gateway constructs
                   the separate Records admission bound to the exact schedule. */
        }
        item draftUpdate : UC01DraftEffectBinding[0..1] default = () {
            doc /* Required for the governed draft source commit only. The
                   gateway pairs it with the exact R4 recordUpdate under the
                   same authenticated invocation and effect ID. */
        }
        item draftValidationRegistration : UC01DraftValidationRegistration[0..1] default = () {
            doc /* Distinct registration-only updateProject. Pair the same
                   invocation and effect ID with the exact registration-only
                   recordUpdate. draftUpdate must be absent. A missing or
                   contradictory binding cannot fall back to another update. */
        }
    }

    item def StagedWorkflowResult {
        doc /* Ordered proposed effects during an invocation and the modeled
               reply when available. The gateway authorizes each effect
               before it executes or releases a result. */
        item reply : WorkflowReply[0..1];
        item effects : StagedEffect[*] ordered;
    }

    item def StagedEffectReceipt {
        doc /* The gateway's result for one proposed effect. The invocation
               receives its produced or suppressed outcome and any blocker. */
        attribute effectId : String;
        attribute outcome : String;
        attribute blocker : String[0..1];
        item firstNeedsSettlement : UC01FirstNeedsSettlement[0..1] default = () {
            doc /* Matching known settlement only, never the protected
                   live writer admission. The outer effect ID and exclusive
                   mode agree with the settlement. The produced effect
                   reports a passed effect fence. Once forwarded, either
                   committed or noCommit may settle in Records. Suppression
                   before forwarding carries no Records settlement. A passed
                   fence or omitted settlement proves no store outcome. */
        }
        item draftUpdate : UC01DraftEffectReceipt[0..1] default = ();
        item draftValidationRegistration : UC01DraftValidationRegistrationReceipt[0..1] default = () {
            doc /* Only the paired registration settlement of this effect.
                   An effect permit alone cannot attest a Records registration. */
        }
    }

    port def WorkflowDispatchPort {
        doc /* Provider view for a workflow owner. Its gateway connection
               dispatches only its assigned operations and mediates provider
               requests and observations within the active invocation. */
        in item dispatch : WorkflowDispatch;
        out item staged : StagedWorkflowResult[0..1];
        in item effectReceipt : StagedEffectReceipt[0..1];
        in item draftEditRules : UC01DraftRuleEvidence[0..1] default = () {
            doc /* Only from the gateway to Design Control after the matching
                   authorized semantic observation. Design Control uses
                   the initial complete evaluation before staging an edit. */
        }
        out item modelRequest : ModelEvidenceCall[0..1] {
            doc /* Early simulation launch and lookup operations are rejected
                   on this shared lane for every workflow owner. */
        }
        in item modelEvidence : ModelEvidenceResult[0..1];
        out item repositoryRequest : RepositoryEvidenceCall[0..1];
        in item repositoryEvidence : RepositoryEvidenceResult[0..1];
        in item firstNeedsRecoveryReference : UC01FirstNeedsRecoveryReference[0..1] {
            doc /* Independent protected reference before possible write
                   forwarding or at fresh authorized recovery enrollment.
                   Do not derive it from a writer response. Design Control
                   receives it only for the exact current owner scope. */
        }
        out item firstNeedsRecoverySelection : UC01FirstNeedsRecoverySelection[0..1] {
            doc /* Private Design Control settlement-only lookup. Gateway
                   resolves the retained key and independently authorizes
                   the current exchange. No ordinary Records selector can
                   supply the original key on this owner lane. */
        }
        in item firstNeedsRecoveryObservation : UC01FirstNeedsRecoveryObservation[0..1];
        out item recordSelection : RecordSelection[0..1];
        in item projectRecords : ProjectRecordsResult[0..1] {
            doc /* Only the authorized projection for this workflow owner.
                   Omit activeDraftPolicy. For governed edits the gateway
                   supplies draftEditRules, without rule bytes. */
        }
        out item recordUpdate : ProjectRecordUpdate[0..1];
        in item commitReceipt : StoreReceipt[0..1];
        in item planningAdmission : PlanningAdmissionProof[0..1] {
            doc /* Issue only after authenticating the caller, proving scoped
                   unused invocation authority, and settling prior effects. */
        }
        in item planningRetrySubmission : TrustedPlanningRetryRequest[0..1] {
            doc /* Queue a distinct authenticated submission at its actual
                   owner while the admitted effect is outstanding. */
        }
        out item planningRetryReady : TrustedPlanningRetryRequest[0..1] {
            doc /* The owner selects one retained submission only when
                   a retry can obtain fresh scoped admission evidence. */
        }
        out item planningRefusals : TrustedQueuedPlanningRefusal[*] {
            doc /* Individually correlated owner notices from a settled
                   closure. Forward each only to its admitted caller. */
        }
        in item planningRestore : PlanningSaveCheckpointObservation[0..1] {
            doc /* Restore the single rightful owner before replaying a
                   retained settlement for a reconstructed receiver. The owner
                   decodes the exact verified bytes to its typed restore event. */
        }
        in item planningOutcome : PlanningSettlementProof[0..1] {
            doc /* Deliver only correlated authoritative evidence to the
                   owning receiver; neither commit nor delivery is inferred. */
        }
        out item checkTarget : VerificationTarget[0..1];
        in item runnerEvidence : RunnerObservation[0..1];
        out item earlySimulationCall : EarlySimulationCall[0..1] {
            doc /* Only Design Control requests admission, launch or terminal
                   observation for its retained authenticated UC01 attempt.
                   Other owners and generic forwarding cannot use this lane. */
        }
        in item earlySimulationReceipt : EarlySimulationReceipt[0..1] {
            doc /* Operation Gateway correlates one typed receipt with the
                   outstanding exchange and its matching UC01 attempt. */
        }
    }
}
