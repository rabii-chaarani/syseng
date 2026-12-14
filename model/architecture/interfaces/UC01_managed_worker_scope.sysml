package SysengUC01ManagedWorkerScope {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01ManagedEndpointAuthority::UC01ManagedDaemonIdentity;

    enum def UC01ManagedWorkerKind {
        doc /* Native workers with separately enforced execution authority. */
        enum goTool;
        enum gitTool;
        enum openSysmlTool;
    }

    enum def UC01ManagedWorkerAccess {
        doc /* The access authorized for this worker and one scoped resource. */
        enum readOnly;
        enum readWrite;
    }

    item def UC01ManagedWorkerGrant {
        doc /* Opaque reference to one broker-resolved resource capability.
               No worker grant can include an authority store, protected
               Records writes or a privileged IPC endpoint. */
        attribute resourceId : String;
        attribute access : UC01ManagedWorkerAccess;
    }

    item def UC01ManagedWorkerAdmission {
        doc /* The managed broker binds exact approved worker, project,
               registered repository, work directory and scratch scope to
               this one work exchange and established isolated credential or
               OS confinement. Unnecessary resource grants are absent, and
               permitted access mode for each present grant is explicit.
               Use the authorized private provider launch exchange and
               enforce the worker boundary before actual execution. Immutable
               repository and canonical base access for first Needs is
               read-only. Permit writes only to authorized isolated scratch.
               Never hand off paths or descriptors for reservation, protected
               Records, credentials or privileged endpoints. Refuse an
               unverifiable resource route or worker boundary before launch. */
        item daemon : UC01ManagedDaemonIdentity;
        item exchange : EvidenceExchange;
        attribute projectId : String;
        attribute kind : UC01ManagedWorkerKind;
        attribute executableIdentity : String;
        attribute workerPolicyId : String;
        item workGrant : UC01ManagedWorkerGrant[0..1];
        item repositoryGrant : UC01ManagedWorkerGrant[0..1];
        item scratchGrant : UC01ManagedWorkerGrant[0..1];
    }

    item def UC01ManagedWorkerObservation {
        doc /* Independently match the actual launched process, executable and
               confinement to the exact pre-exec authorized private work.
               The observation cannot supply missing launch authority or
               repair a mismatched handoff. */
        item admitted : UC01ManagedWorkerAdmission;
        attribute observedExecutableIdentity : String;
        attribute workerProcessId : Integer;
        attribute workerEffectiveUserId : Integer;
        attribute workerLifetimeIdentity : String;
        attribute observedWorkerPolicyId : String;
    }
}
