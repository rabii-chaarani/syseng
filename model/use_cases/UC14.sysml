package SysengUC14 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::ModelAnExistingCodebase;

    use case def <UC14> CreateSysMLModelFromExistingCodebase {
        doc /* The engineer asks the AI agent to model an existing codebase
               and identifies the scope. The agent identifies the revision
               or snapshot in scope and asks Syseng for implementation
               evidence. Syseng returns the supported evidence to the agent
               with source references and the examined version. The agent
               uses it to draft a SysML v2 model of the implemented structure
               and behaviour, linking model elements to supporting code or
               test evidence where available.

               The agent submits the draft to Syseng. Syseng returns the
               status of the checks on that draft as passed, failed or
               incomplete, with applicable findings and the blocker when
               the status is incomplete. The agent presents the draft,
               examined version, supporting evidence, gaps and actual
               validation status to the engineer. That status describes
               the SysML v2 checks. Implementation claims are tied to
               cited evidence. If the engineer gives corrections, the agent
               revises the draft and submits it for validation again.

               If the snapshot is unavailable or the scope is unclear,
               Syseng tells the agent what blocked examination and which
               information is needed. The agent asks the engineer for that
               information. If evidence is incomplete within the scope,
               Syseng returns the supported evidence and identifies the
               unresolved elements and the evidence needed. The agent
               models the supported portions and presents those gaps. */
        subject system : Syseng;
        actor engineer : HumanEngineer;
        actor agent : AIAgent;

        objective {
            doc /* Give the engineer a reviewable SysML v2 model of the
                   codebase's implemented structure and behaviour, with
                   the examined version, supporting evidence and gaps. */
        }
    }

    dependency existingCodebaseModellingNeed from CreateSysMLModelFromExistingCodebase
        to ModelAnExistingCodebase;
}
