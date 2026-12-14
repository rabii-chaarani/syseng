package SysengOperationGateway {
    private import SysengUC15Lifecycle::UC15AttemptLifecycle;
    private import SysengClientPorts::*;
    private import SysengWorkflowDispatchInterface::WorkflowDispatchPort;
    private import SysengRecordsInterface::ProjectRecordsPort;
    private import SysengModelEvidenceInterface::ModelEvidencePort;
    private import SysengRepositoryEvidenceInterface::RepositoryEvidencePort;
    private import SysengVerificationExecutionInterface::VerificationExecutionPort;

    part def OperationGateway {
        doc /* Owns admission and holds the broker's authority to produce
               governed effects. Binds each pass to the observed attempt,
               operation, route, workflow and step. Coordinates each final
               check and effect with changes to the controlling policy.
               Independent edit rules still apply. A repeat gets a fresh
               attempt and repeated effect outcomes retain their order. */
        port agentTools : AgentDispatchPort;
        port hostObservations : HostObservationPort;
        port engineerWork : EngineerWorkflowPort;
        port design : ~WorkflowDispatchPort;
        port plans : ~WorkflowDispatchPort;
        port generation : ~WorkflowDispatchPort;
        port review : ~WorkflowDispatchPort;
        port evidence : ~WorkflowDispatchPort;
        port records : ~ProjectRecordsPort;
        port modelAccess : ~ModelEvidencePort;
        port repositoryAccess : ~RepositoryEvidencePort;
        port checks : ~VerificationExecutionPort;

        part operationAttempt[0..*] {
            exhibit state lifecycle : UC15AttemptLifecycle;
        }
    }
}
