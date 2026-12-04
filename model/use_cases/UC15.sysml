package SysengUC15 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::EnforceSysengToolAndWorkflowUse;

    use case def <UC15> EnforceRequiredToolsAndWorkflow {
        doc /* The engineer identifies the required Syseng tools and
               approves the workflow for the project. When the AI agent
               attempts project work, Syseng checks the operation against
               the applicable tool and approved workflow step. The
               operation passes this check when it uses the required tool
               and the workflow permits it at that step.

               If the agent attempts to bypass a required tool or step,
               Syseng blocks the operation before it takes effect. It
               tells the agent why the operation was blocked and which
               tool or workflow step is required. The agent can retry
               through the required path.

               If Syseng cannot determine which approved workflow applies
               or a required tool is unavailable, it blocks the affected
               operation and reports the blocker to the agent. The agent
               can retry after the blocker is resolved. */
        subject system : Syseng;
        actor engineer : HumanEngineer;
        actor agent : AIAgent;

        objective {
            doc /* Ensure project operations use the required Syseng tools
                   and follow the applicable approved workflow. A blocked
                   operation gives the agent a specific reason and the
                   information needed to proceed. */
        }
    }

    dependency toolAndWorkflowEnforcementNeed from EnforceRequiredToolsAndWorkflow
        to EnforceSysengToolAndWorkflowUse;
}
