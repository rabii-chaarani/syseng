package SysengUC06 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::HumanEngineer;
    private import SysengNeeds::UnderstandTheSoftware;

    use case def <UC06> InvestigateAFailingFeature {
        doc /* When a feature fails, the engineer identifies it to Syseng
               and supplies any observed symptoms. Syseng finds the modelled
               behaviour for the feature and presents the relevant actions,
               expected outcomes and available links to implementation
               functions. It relates the symptom to the expected behaviour
               where the evidence supports a comparison.

               If the feature selection is missing, matches no feature or
               is ambiguous, Syseng reports the problem so the engineer
               can clarify the request.
               If model or implementation evidence is incomplete, Syseng
               returns the available context and identifies the gaps. */
        subject system : Syseng;
        actor engineer : HumanEngineer;

        objective {
            doc /* Give the engineer enough context about the failing
                   feature to guide investigation and repair with the AI
                   coding agent. */
        }
    }

    dependency failingFeatureNeed from InvestigateAFailingFeature
        to UnderstandTheSoftware;
}
