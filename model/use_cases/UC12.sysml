package SysengUC12 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::AIAgent;
    private import SysengNeeds::UnderstandCodeChangeImpact;

    use case def <UC12> AssessCodeChangeImpact {
        doc /* The AI agent asks Syseng to assess a proposed or completed
               code change and identifies the repository state in scope.
               Syseng identifies the code elements and behaviours the change
               could affect directly or through dependencies. It returns
               the impact scope and explains the dependency paths behind
               downstream effects.

               If Syseng cannot resolve the change or its dependencies,
               it identifies the unresolved parts and reports the impacts
               it can establish. The agent can clarify the change or supply
               missing context and submit a new request. */
        subject system : Syseng;
        actor agent : AIAgent;

        objective {
            doc /* Give the AI agent the direct and downstream impact of a
                   code change, with evidence for the reported scope. */
        }
    }

    dependency codeChangeImpactNeed from AssessCodeChangeImpact
        to UnderstandCodeChangeImpact;
}
