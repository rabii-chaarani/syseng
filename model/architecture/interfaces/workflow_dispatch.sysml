package SysengWorkflowDispatchInterface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengUC15Interface::AgentAttempt;
    private import SysengModelEvidenceInterface::*;
    private import SysengRepositoryEvidenceInterface::*;
    private import SysengRecordsInterface::*;
    private import SysengUC09TraceSelectionInterface::TraceRepositoryGraphSelection;
    private import SysengUC10Evidence::VerificationTarget;
    private import SysengVerificationExecutionInterface::RunnerObservation;
    private import SysengUC01EarlySimulationInterface::EarlySimulationCall;
    private import SysengUC01EarlySimulationInterface::EarlySimulationReceipt;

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
    }

    port def WorkflowDispatchPort {
        doc /* Provider view for a workflow owner. Its gateway connection
               dispatches only its assigned operations and mediates provider
               requests and observations within the active invocation. */
        in item dispatch : WorkflowDispatch;
        out item staged : StagedWorkflowResult[0..1];
        in item effectReceipt : StagedEffectReceipt[0..1];
        out item modelRequest : ModelEvidenceCall[0..1] {
            doc /* Early simulation launch and lookup operations are rejected
                   on this shared lane for every workflow owner. */
        }
        in item modelEvidence : ModelEvidenceResult[0..1];
        out item repositoryRequest : RepositoryEvidenceCall[0..1];
        in item repositoryEvidence : RepositoryEvidenceResult[0..1];
        out item recordSelection : RecordSelection[0..1];
        in item projectRecords : ProjectRecordsResult[0..1];
        out item recordUpdate : ProjectRecordUpdate[0..1];
        in item commitReceipt : StoreReceipt[0..1];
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
