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

               Apply tool and workflow checks to standalone design work.
               Route draft storage and validation through the existing
               Records and Model Evidence ports. Standalone submissions
               cannot apply changes to a working model or repository.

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
               unavailable and prevents entry.

               The first Needs initialization effect is exclusive to the
               admitted complete interview's Design Control occurrence.
               Bind it to the independent first-state proof and exact current
               base. Under the current policy fence, the native broker must
               obtain a new durable reservation in the protected deployment
               record before admitting the exact Records writer once. A
               reservation is never a transferable permit or a retry token.
               If that reservation and Records do not corroborate each other,
               or either cannot be read, suppress new entry. After a possible
               entry, reconcile read-only. Fresh authority can be considered
               only once the old proof is retired and exact arbitration
               establishes no commit. For managed macOS first use, accept
               this authority only within the mutually authenticated managed
               broker session with the active protected reservation domain.
               Bind both OS-authenticated managed messages to their exact
               admitted roles and currently enrolled live process instances.
               Require one-use proof from the enrolled process-held key for
               the actual canonical message on each incoming lane and for
               the independently authenticated daemon reply. Bind the proof
               to recipient, direction, role, installation, project, profile,
               session, operation, exact attempt and governing policy.
               Consume the two incoming lane challenges before reserving.
               Recheck that admission and both live peers at writer entry.
               The receiver separately verifies and consumes the broker
               reply challenge on receipt before exposing the outcome.
               Reply proof grants no writer authority.
               If managed currentness, message identity or confinement
               cannot be established, first use remains disabled. */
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
