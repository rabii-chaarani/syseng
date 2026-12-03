package SysengUC07 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::HumanEngineer;
    private import SysengNeeds::ReviewTheDesign;

    use case def <UC07> ReviewAnExistingDesign {
        doc /* The engineer selects an existing SysML v2 model and starts
               a standalone design review. Syseng presents the modelled
               architecture and interfaces alongside the applicable needs,
               requirements and constraints. The engineer uses that material
               to judge whether the design fits the intended system.

               If Syseng cannot read the selected model, it reports the
               blocker. If design elements or their links to review criteria
               are missing, Syseng identifies the gaps and presents the
               material it can resolve. */
        subject system : Syseng;
        actor engineer : HumanEngineer;

        objective {
            doc /* Give the engineer the design and its governing criteria
                   in a form they can examine during a standalone review. */
        }
    }

    dependency designReviewNeed from ReviewAnExistingDesign to ReviewTheDesign;
}
