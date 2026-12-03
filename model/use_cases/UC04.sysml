package SysengUC04 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::GenerateNewRepositoryStructure;

    use case def <UC04> GenerateStructureForNewRepository {
        doc /* When the engineer asks to set up a new repository, the AI
               agent submits the SysML v2 model to Syseng. Syseng derives
               the initial repository layout from the modelled components
               and returns the scaffold to the agent for setup.

               If Syseng cannot read the model or determine the layout,
               it reports what prevented generation. The agent can submit
               a new request once the blocker is addressed. */
        subject system : Syseng;
        actor engineer : HumanEngineer;
        actor agent : AIAgent;

        objective {
            doc /* Give the engineer a starting layout for a new repository
                   that reflects the modelled components. */
        }
    }

    dependency newRepositoryStructureNeed from GenerateStructureForNewRepository
        to GenerateNewRepositoryStructure;
}
