package SysengUC03 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::GenerateComponentStructureFromModel;

    use case def <UC03> GenerateComponentStructure {
        doc /* The engineer asks the AI agent for the structure of a selected
               component. The agent invokes Syseng with the SysML v2 model,
               the component selection and the intended use: initial setup
               or comparison with an existing implementation.

               Syseng resolves the selection to one component and generates
               its folders, modules, internal parts, interfaces and
               dependencies from the model. A category is empty only when
               the model establishes that it has no entries. For a new
               component, Syseng returns the initial structure for the agent
               to use in setup. For an implemented component, Syseng
               returns the expected structure for comparison only. Both
               uses are read-only for the working model and source repository.

               If the model is unreadable, the selection matches no
               component or multiple components, or any structural category
               cannot be resolved from the model, Syseng returns only a
               failure report identifying the reason and any unresolved
               selection or categories. The agent can submit a new request
               once the blocker is addressed. Any model edit proposed by the
               agent is a separate action governed by the engineer's
               existing authorisation rules. */
        subject system : Syseng;
        actor engineer : HumanEngineer;
        actor agent : AIAgent;

        objective {
            doc /* Give the engineer a model-derived component structure
                   that can be used for initial setup or compared with
                   the existing implementation. */
        }
    }

    dependency componentStructureNeed from GenerateComponentStructure
        to GenerateComponentStructureFromModel;
}
