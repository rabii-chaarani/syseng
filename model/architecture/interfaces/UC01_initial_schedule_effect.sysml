package SysengUC01InitialScheduleEffect {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01DraftPreparationInterface::UC01DraftStageSchedule;
    private import SysengUC01ManagedFirstNeedsSession::UC01ManagedFirstNeedsSession;
    private import SysengUC01ManagedWorkerScope::UC01ManagedWorkerObservation;

    item def UC01FirstNeedsProposal {
        doc /* Design Control alone stages this exact updateProject proposal
               after the governed interview completed within this invocation.
               The paired request must describe the default schedule owned
               by that interview. It supplies no first-state authority. */
        item exchange : EvidenceExchange;
        attribute effectId : String;
        item schedule : UC01DraftStageSchedule;
    }

    item def UC01FirstNeedsEffectKey {
        doc /* Gateway binds the proposal to the admitted caller, actual
               complete interview and exact operation policy. It resolves the
               base from current protected deployment proof and independently
               verifies the registered immutable entry. The exact ordered
               default schedule from the owner proposal forms part of the
               effect identity and every matching Records settlement.
               Identifiers are opaque assertions only on the owner lane. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute effectId : String;
        attribute admittedAttemptId : String;
        attribute interviewFingerprint : String;
        item schedule : UC01DraftStageSchedule;
        item base : BoundModelSelection;
        attribute proofId : String;
        attribute proofRevision : String;
        attribute reservationId : String;
        attribute policyRevision : String;
    }

    item def UC01FirstNeedsWriterAdmission {
        doc /* Records-only projection for one live writer entry. Gateway
               verifies this exact newly obtained protected reservation
               against the fresh Records provisioning counterpart, and checks
               policy at actual entry. A persisted reservation, prior reply,
               restorable image or missing counterpart cannot authorize
               renewed entry. Execution capability is in the live fenced
               call, never in a serialized admission or its identifiers.
               The macOS managed admission requires current independently
               verified installer, daemon, project, principal, profile,
               session and peer-lane evidence for the same invocation.
               The managed exchange is the exact key exchange, and the
               authorized caller scope equals the key caller. Both lanes
               match the current managed installation and their distinct
               enrolled kernel identities. Both messages also match
               syseng_design, the exact admitted attempt and the key's
               canonical interview fingerprint. Use only the still-live
               accepted managed sessions for this writer admission. */
        item key : UC01FirstNeedsEffectKey;
        item managedSession : UC01ManagedFirstNeedsSession;
        item workerObservation : UC01ManagedWorkerObservation[0..1] {
            doc /* Require matched prior authorization and actual confined
                   launch on the private worker exchange whenever Gateway
                   relies on worker-produced evidence for this admission.
                   Missing or mismatched evidence suppresses the writer. */
        }
        attribute expectedFirstStateVersion : String;
    }

    item def UC01FirstNeedsCreate {
        doc /* Records-only compare-and-create. Require the same guarded
               admission and directly observed current first-state version.
               Verify no earlier Design, schedule or scenario authority; do
               not infer first use from missing rows or restore. Records
               creates the empty Design, exact admitted schedule in the
               key, new design version, consumption and original settlement
               atomically. There is no second schedule input. Failed or
               refused entry leaves no partial Design and does not release
               the protected reservation. */
        item admission : UC01FirstNeedsWriterAdmission;
    }
}
