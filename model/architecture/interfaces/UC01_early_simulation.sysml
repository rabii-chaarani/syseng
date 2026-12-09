package SysengUC01EarlySimulationInterface {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import ControlFunctions::exists;
    private import SysengWorkflowContracts::EngineerCall;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengWorkflowContracts::WorkflowReply;
    private import SysengDesignTypes::SimulationRequest;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01Drafts::UC01RevisionBinding;
    private import SysengUC01EarlyObservations::*;
    private import SysengUC01Simulation::UC01SimulationEvidence;
    private import SysengUC01ScenarioRecords::UC01ScenarioAgreementRecord;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreement::UC01VerifiedEarlyScenario;

    item def RequestEarlySimulation :> EngineerCall {
        doc /* Selects a current retained design revision and one agreed scenario.
               Syseng assigns the attempt. The protected operation establishes
               the caller, project and explicit intent from the authenticated ingress. */
        item revision : UC01RevisionBinding;
        attribute scenarioId : String;
    }

    item def EarlySimulationReply :> WorkflowReply {
        doc /* The retained Design Control occurrence reports its terminal outcome.
               A confirmed start survives missing terminal evidence. Early evidence
               is present only for a correlated terminal observation. */
        item target : UC01EarlyTarget;
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item started : UC01EarlyStart[0..1];
        item earlyEvidence : UC01SimulationEvidence[0..1];
    }

    item def EarlySimulationCall {
        doc /* A Design Control exchange with the Operation Gateway within
               the authenticated invocation for this exact retained attempt.
               Supply exactly one of admission, launch and terminalLookup.
               Design Control allocates a request ID under the assigned
               invocation. The gateway registers the exchange once on this lane. */
        item exchange : EvidenceExchange;
        item admission : EarlySimulationAdmission[0..1];
        item launch : EarlySimulationLaunch[0..1];
        item terminalLookup : EarlySimulationTerminalLookup[0..1];
    }

    item def EarlySimulationReceipt {
        doc /* The gateway's one response to the matching outstanding call.
               Supply exactly the receipt corresponding to that operation. */
        item exchange : EvidenceExchange;
        item admission : EarlySimulationAdmissionReceipt[0..1];
        item launch : EarlySimulationLaunchReceipt[0..1];
        item terminalLookup : EarlySimulationTerminalReceipt[0..1];
    }

    item def EarlySimulationAdmission {
        doc /* Check the selection against the established engineer intent
               and the active invocation's governing prerequisites. The trusted
               Design Control exchange carries the exact agreement read during
               selection. The gateway compares it with current Design Control
               owner authority and its independent fresh Records read. It
               retains the matching Records authority with the attempt. */
        item selected : UC01EarlySelection;
        item intent : UC01EarlyIntent;
        item atSelection : UC01AcceptedEarlyScenario[0..1] default = ();
    }

    item def EarlySimulationAdmissionReceipt {
        doc /* An admitted target records a current check, without starting
               execution. Absent when the check fails or cannot be established. */
        item admitted : UC01EarlyTarget[0..1];
    }

    item def EarlySimulationLaunch {
        doc /* The gateway requires its own successful admission retained
               for the same active invocation and exact selection.
               The owner-supplied admitted target is checked against that record.
               The gateway rechecks current owner and Records authority
               under the owner invalidation and policy synchronization
               boundary. It marks the invocation's single entry used under
               that boundary before dispatch. */
        item selected : UC01EarlySelection;
        item admitted : UC01EarlyTarget;
    }

    item def EarlySimulationLaunchReceipt {
        doc /* Only verified simulator entry produces a start. Only observed
               denial at the entry gate produces a refusal. These are mutually
               exclusive. Unknown entry evidence leaves both absent. */
        item observedStart : UC01EarlyStart[0..1];
        item observedRefusal : UC01EarlyRefusal[0..1];
        attribute diagnostic : String[0..1];
    }

    item def EarlySimulationTerminalLookup {
        doc /* Observe a confirmed run associated with this invocation. */
        item run : UC01EarlyStart;
    }

    item def EarlySimulationTerminalReceipt {
        doc /* Terminal evidence is present only for the same observed run.
               An unavailable lookup returns an absent observation. */
        item terminal : UC01EarlyTerminal[0..1];
    }

    item def EarlySimulationRunnerLaunch {
        doc /* The gateway submits this exact target and agreed scenario with
               the immutable materialization of the retained revision and its
               canonical entry after final authorization. The materialization
               may differ from the base snapshot before full assembly.
               The gateway assigns a separate provider exchange.
               The model provider enters the scenario at most once for the attempt. */
        item target : UC01EarlyTarget;
        item agreedScenario : SimulationRequest;
        item executableScenario : UC01VerifiedEarlyScenario[0..1] default = () {
            doc /* The gateway binds the exact independently verified and still
                   current project agreement. A missing closure prevents entry. */
        }
    }

    item def EarlySimulationRunnerStart {
        doc /* Independently observed entry on the exact materialized model.
               The provider establishes the canonical entry, immutable scope,
               retained revision fingerprint and actual agreed scenario from
               the bytes and scenario executed. */
        item model : BoundModelSelection;
        item run : UC01EarlyStart;
        item observedClosure : UC01VerifiedEarlyScenario[0..1] default = () {
            doc /* The adapter establishes actual base, overlay, executable
                   dependencies, entry, qualified action and input binding
                   from what entered. It preserves the independent expectation
                   used for this invocation. */
        }
    }

    enum def EarlySimulationLaunchLane {
        doc /* The actual dispatch lane established by the gateway. */
        enum earlySimulation;
        enum sharedModelRequest;
        enum genericForwarding;
    }

    item def EarlySimulationAdmissionBinding {
        doc /* Gateway-owned evidence retained after successful admission of
               the authenticated UC01 operation and its exact selection.
               Only the unconsumed admission is eligible for launch. */
        attribute invocationId : String;
        item selected : UC01EarlySelection;
        item scenarioAuthority : UC01ScenarioAgreementRecord[0..1] default = () {
            doc /* The gateway's own successful Project Records read at
                   admission. A launch also requires the still-current record. */
        }
    }

    calc def HasBoundEarlySimulationAdmission {
        doc /* Checks the trusted live route and the gateway's own admission
               before a launch may reach the final authorization check.
               The active invocation, lane, owner and record come from the gateway. */
        in item call : EarlySimulationCall;
        in attribute lane : EarlySimulationLaunchLane;
        in attribute designControlConnection : ScalarValues::Boolean;
        in attribute activeInvocationId : String;
        in item retainedAdmission : EarlySimulationAdmissionBinding[0..1];
        return attribute bound : ScalarValues::Boolean =
            if lane == EarlySimulationLaunchLane::earlySimulation and
                designControlConnection and call.launch->notEmpty() and
                call.admission->isEmpty() and call.terminalLookup->isEmpty() and
                HasEarlyIdentity(call.exchange.requestId) and
                call.exchange.invocationId == activeInvocationId
            ?
                retainedAdmission->exists {
                    in record : EarlySimulationAdmissionBinding;
                    record.invocationId == activeInvocationId and
                    record.selected.target.attemptId == activeInvocationId and
                    SameEarlyTarget(record.selected.target, call.launch.admitted) and
                    SameEarlyTarget(record.selected.target, call.launch.selected.target) and
                    record.selected.scenario->notEmpty() and call.launch.selected.scenario->notEmpty() and
                    HasEarlyIdentity(record.selected.scenario.scenarioName) and
                    record.selected.scenario.scenarioName == call.launch.selected.scenario.scenarioName
                }
            else false;
    }
}
