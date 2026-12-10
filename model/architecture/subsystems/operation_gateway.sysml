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
               attempt and repeated effect outcomes retain their order.

               For a governed UC01 edit, recheck the active engineer
               enrollment and exact rule authority through Records within
               this policy boundary. Evaluate the current complete rules
               against the authenticated attempt and independently observed
               affected work. Activation, replacement and revocation take
               effect when verified deployment state is applied under this
               same fence. Order that transition against actual Records
               writer entry, including delayed entry after dispatch. A
               winning revocation or replacement prevents entry under old
               authority. If the writer enters first, Project Records
               compares the current design version, predecessor,
               independently observed approved inputs and governing policy
               at the atomic commit. Observe one settlement or reconcile
               an unknown result
               before a fresh edit, without replaying the writer. Missing,
               stale, foreign or substituted evidence leaves the rule
               unavailable and prevents entry. */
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
