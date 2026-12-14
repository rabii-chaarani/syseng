package SysengUC01TimingVerificationExecution {
    private import ScalarValues::Integer;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengUC01Workflow::*;
    private import VerificationCases::VerdictKind;

    item def TimingExample {
        doc /* A caller and inputs for early and scheduled simulation. */
        attribute requester : UC01Actor;
        item earlyRun : UC01AgreedScenario;
        item revision : UC01RevisionBinding;
        item transcript : UC01DesignRequest;
        attribute expectedEarly : UC01Outcome;
        attribute expectedScheduled : Integer;
    }

    analysis def CheckSimulationTiming {
        doc /* Compare early simulation before full assembly and scheduled simulation at final validation. */
        subject system : Syseng;
        in item example : TimingExample;
        out attribute earlyDisposition : UC01Outcome;
        out attribute scheduledCount : Integer;
        objective { doc /* Verify early authorization and scheduled model observations. */ }

        first start;
        then action early : RunEarlySimulation {
            in attribute :>> requester = example.requester;
            in item :>> scenario = example.earlyRun;
            in item :>> currentRevision = example.revision;
        }
        then action scheduled : DesignNewSystemWorkflow {
            in item :>> request = example.transcript;
        }
        then action observe {
            assign earlyDisposition := if early.earlyEvidence->notEmpty() ? early.earlyEvidence.outcome
                else UC01Outcome::notRequested;
            assign scheduledCount := if scheduled.designResult.finalEvidence->notEmpty() ?
                (if scheduled.designResult.finalEvidence.simulationEvidence->notEmpty()
                    ? scheduled.designResult.finalEvidence.simulationEvidence.results->size() else 0) else 0;
        }
        then done;
        return verdict : VerdictKind =
            if earlyDisposition == example.expectedEarly and scheduledCount == example.expectedScheduled
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification09 from SysengUC01Verification::VerifySimulationTiming to CheckSimulationTiming;
}
