package SysengUC05 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::GenerateSourceCodeFromModel;

    use case def <UC05> GenerateSourceCode {
        doc /* The engineer asks the AI agent to generate source code from
               a SysML v2 model. The agent submits the model and identifies
               the target language for the request.

               Syseng generates working source code for the parts whose
               behaviour and dependencies the model specifies in enough
               detail. Where the behaviour needs more detail, Syseng
               generates the interfaces and stubs the model supports. It
               returns the generated files to the agent and identifies
               where implementation remains.

               If Syseng cannot read the model or use the requested target
               language, it reports the blocker. If a model gap prevents
               even an interface or stub for a part, Syseng returns any
               files it can generate as an incomplete result and identifies
               the affected parts and unresolved dependencies. If it cannot
               generate any files, it reports what blocked generation.
               The agent can submit a new request once a blocker is
               addressed. */
        subject system : Syseng;
        actor engineer : HumanEngineer;
        actor agent : AIAgent;

        objective {
            doc /* Give the engineer source code derived from the model,
                   with working implementations where sufficiently specified
                   and interfaces and stubs for remaining implementation. */
        }
    }

    dependency sourceGenerationNeed from GenerateSourceCode
        to GenerateSourceCodeFromModel;
}
