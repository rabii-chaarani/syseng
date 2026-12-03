package SysengUC13 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::AIAgent;
    private import SysengNeeds::IdentifyCodeElementsToChange;

    use case def <UC13> LocateCodeElementsToEdit {
        doc /* Before opening source files, the AI agent describes the
               intended change and identifies the repository state to
               Syseng. Syseng returns the exact code elements to edit, such
               as functions, classes and traits, with their qualified names,
               definition locations and relevance to the requested change.
               The agent uses those locations to navigate to the source.

               If Syseng cannot establish the complete set of exact targets
               from the submitted intent and repository state, it identifies
               what remains unresolved and labels the result incomplete.
               This includes missing or ambiguous evidence. For any exact
               target it returns, Syseng gives the qualified name,
               definition location and relevance to the change. The agent
               can clarify the request and submit it again. */
        subject system : Syseng;
        actor agent : AIAgent;

        objective {
            doc /* Let the AI agent identify and locate the specific code
                   elements to edit before reading their source files. */
        }
    }

    dependency codeNavigationNeed from LocateCodeElementsToEdit
        to IdentifyCodeElementsToChange;
}
