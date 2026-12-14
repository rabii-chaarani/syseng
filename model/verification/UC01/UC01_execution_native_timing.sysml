package SysengUC01NativeTimingVerificationExecution {
    private import ControlFunctions::exists;
    private import ControlFunctions::forAll;
    private import ScalarValues::Integer;
    private import SequenceFunctions::isEmpty;
    private import SequenceFunctions::size;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;

    item def NativeTimingCriteria {
        doc /* Group verdicts from an independently observed VC-UC01-09
               procedure on one exact native build, configuration and model.
               Each group has the mandatory controls in the procedure. */
        attribute authenticatedAuthority : VerdictKind[0..1] {
            doc /* Protected caller, operation, project, current selection and effect authority. */
        }
        attribute executedRevisionAndScenario : VerdictKind[0..1] {
            doc /* Exact retained materialization, canonical entry and scenario. */
        }
        attribute singleLaunchAndReplay : VerdictKind[0..1] {
            doc /* One authorized entry, consumed-attempt refusal and fresh reauthorization. */
        }
        attribute observationAndPublication : VerdictKind[0..1] {
            doc /* Native entry and terminal observation, gateway receipt and caller verdict. */
        }
        attribute containmentAndRecovery : VerdictKind[0..1] {
            doc /* Confined worker access, evidence ordering, and controlled stop and restart. */
        }
        attribute scheduledAndRetainedState : VerdictKind[0..1] {
            doc /* Scheduled final-validation order and unchanged retained design approvals. */
        }
    }

    calc def SummarizeNativeTimingVerdicts {
        doc /* An observed failure takes precedence. Pass requires all its
               inputs to pass. Unavailable evidence remains inconclusive. */
        in attribute results : VerdictKind[*] ordered nonunique;
        in attribute requiredCount : Integer;
        return attribute verdict : VerdictKind =
            if results->exists { in result : VerdictKind; result == VerdictKind::fail }
            ? VerdictKind::fail
            else if results->size() == requiredCount and
                results->forAll { in result : VerdictKind; result == VerdictKind::pass }
            ? VerdictKind::pass else VerdictKind::inconclusive;
    }

    calc def CheckNativeTimingPlatform {
        doc /* Summarize all mandatory controls for one deployed platform. An
               absent native configuration result supplies no product verdict. */
        in item observed : NativeTimingCriteria[0..1];
        return attribute verdict : VerdictKind =
            if observed->isEmpty() ? VerdictKind::inconclusive
            else SummarizeNativeTimingVerdicts((observed.authenticatedAuthority,
                observed.executedRevisionAndScenario, observed.singleLaunchAndReplay,
                observed.observationAndPublication, observed.containmentAndRecovery,
                observed.scheduledAndRetainedState), 6);
    }

    analysis def AssessNativeSimulationTimingEvidence {
        doc /* Assess the native product evidence for the existing VC-UC01-09.
               The procedure obtains group verdicts from independent product
               observations with the modeled timing verdict kept separately. */
        subject system : Syseng;
        in item macOSAppleSilicon : NativeTimingCriteria[0..1];
        in item windowsX64 : NativeTimingCriteria[0..1];

        objective {
            doc /* Verify the scheduled and authenticated early simulation timing
                   on both approved native platforms from complete capture. */
        }

        return verdict : VerdictKind = SummarizeNativeTimingVerdicts((
            CheckNativeTimingPlatform(macOSAppleSilicon), CheckNativeTimingPlatform(windowsX64)), 2);
    }

    dependency assessedCase from AssessNativeSimulationTimingEvidence to
        SysengUC01Verification::VerifySimulationTiming;
}
