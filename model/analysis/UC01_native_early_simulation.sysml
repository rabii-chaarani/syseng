package SysengUC01NativeEarlySimulationAnalysis {
    private import ScalarValues::Boolean;
    private import ScalarValues::Integer;
    private import SysengSystem::Syseng;

    enum def EarlySimulationMechanism {
        doc /* Native mechanisms evaluated against the same early-run contract. */
        enum pinnedBoundUsageRepl;
        enum structuredStdio;
        enum derivedInputOverlayRepl;
    }

    enum def MechanismAssessment {
        doc /* Scoped Stage 8 assessment of a mechanism and its controlled evidence. */
        enum rejected;
        enum evidencePending;
        enum candidateForNativeQualification;
    }

    analysis def AssessNativeEarlySimulation {
        doc /* Compare one pinned mechanism against the approved authenticated
               operation, exact retained materialization, canonical scenario,
               independently observed entry and terminal outcome, one-time
               effect and recovery. This analysis recommends a mechanism for
               subsequent native qualification. */
        subject system : Syseng;

        in attribute mechanism : EarlySimulationMechanism;
        in attribute inventoryComplete : Boolean = false {
            doc /* Controlled criteria and limitations are reconciled with the
                   selected mechanism and the approved UC01 contract. */
        }
        in attribute requiredControls : Integer = 0 {
            doc /* Count distinct, applicable controlled mechanism criteria. */
        }
        in attribute passingControls : Integer = 0 {
            doc /* Count applicable controls with complete attributable evidence. */
        }
        in attribute failedControls : Integer = 0 {
            doc /* Count applicable controls with an observed mechanism failure. */
        }

        objective {
            doc /* Recommend a candidate that preserves the approved boundaries
                   and can later be tested on an exact supported native build. */
        }

        return assessment : MechanismAssessment =
            if failedControls > 0 ? MechanismAssessment::rejected
            else if inventoryComplete and requiredControls > 0 and
                passingControls == requiredControls and failedControls == 0
            ? MechanismAssessment::candidateForNativeQualification
            else MechanismAssessment::evidencePending;
    }

    dependency timingRequirement from AssessNativeEarlySimulation to
        SysengUC01Requirements::simulateAtFinalValidationOrOnRequest;
    dependency approvedEarlyCall from AssessNativeEarlySimulation to
        SysengUC01EarlySimulationInterface::RequestEarlySimulation;
    dependency governedLaunchBinding from AssessNativeEarlySimulation to
        SysengUC01EarlySimulationInterface::HasBoundEarlySimulationAdmission;
}
