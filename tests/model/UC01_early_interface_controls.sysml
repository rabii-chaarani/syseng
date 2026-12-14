package UC01EarlyInterfaceControls {
    private import ScalarValues::Boolean;
    private import SysengDesignTypes::SimulationRequest;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01Drafts::UC01RevisionBinding;
    private import SysengUC01EarlyObservations::UC01EarlySelection;
    private import SysengUC01EarlyObservations::UC01EarlyTarget;
    private import SysengUC01EarlySimulationInterface::*;

    item revision : UC01RevisionBinding = new UC01RevisionBinding(
        stageName = "behaviour", revisionKey = "r1", fingerprint = "abc");
    item target : UC01EarlyTarget = new UC01EarlyTarget(
        attemptId = "invocation", revision = revision, scenarioId = "agreed");
    item scenario : SimulationRequest = new SimulationRequest(scenarioName = "actual");
    item differentScenario : SimulationRequest = new SimulationRequest(scenarioName = "other");
    item selection : UC01EarlySelection = new UC01EarlySelection(
        target = target, scenario = scenario);
    item wrongSelection : UC01EarlySelection = new UC01EarlySelection(
        target = target, scenario = differentScenario);
    item exchange : EvidenceExchange = new EvidenceExchange(
        invocationId = "invocation", requestId = "launch");
    item launch : EarlySimulationLaunch = new EarlySimulationLaunch(
        selected = selection, admitted = target);
    item call : EarlySimulationCall = new EarlySimulationCall(
        exchange = exchange, launch = launch);
    item admission : EarlySimulationAdmissionBinding = new EarlySimulationAdmissionBinding(
        invocationId = "invocation", selected = selection);
    item otherAdmission : EarlySimulationAdmissionBinding = new EarlySimulationAdmissionBinding(
        invocationId = "invocation", selected = wrongSelection);

    calc def ValidAdmission {
        return attribute bound : Boolean = HasBoundEarlySimulationAdmission(
            call, EarlySimulationLaunchLane::earlySimulation, true, "invocation", admission);
    }

    calc def MissingAdmission {
        return attribute bound : Boolean = HasBoundEarlySimulationAdmission(
            call, EarlySimulationLaunchLane::earlySimulation, true, "invocation", ());
    }

    calc def WrongLane {
        return attribute bound : Boolean = HasBoundEarlySimulationAdmission(
            call, EarlySimulationLaunchLane::sharedModelRequest, true, "invocation", admission);
    }

    calc def GenericForwarding {
        return attribute bound : Boolean = HasBoundEarlySimulationAdmission(
            call, EarlySimulationLaunchLane::genericForwarding, true, "invocation", admission);
    }

    calc def WrongOwner {
        return attribute bound : Boolean = HasBoundEarlySimulationAdmission(
            call, EarlySimulationLaunchLane::earlySimulation, false, "invocation", admission);
    }

    calc def WrongInvocation {
        return attribute bound : Boolean = HasBoundEarlySimulationAdmission(
            call, EarlySimulationLaunchLane::earlySimulation, true, "another", admission);
    }

    calc def WrongScenario {
        return attribute bound : Boolean = HasBoundEarlySimulationAdmission(
            call, EarlySimulationLaunchLane::earlySimulation, true, "invocation", otherAdmission);
    }
}
