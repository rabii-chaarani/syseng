package SysengUC10 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::HumanEngineer;
    private import SysengNeeds::VerifyTheImplementation;

    use case def <UC10> VerifyLinkedImplementationBehaviour {
        doc /* The engineer selects linked implementation behaviour and
               its SysML verification case. Syseng runs the corresponding
               executable check against the linked functions and compares
               the observed behaviour and outputs with the case criteria.
               Syseng returns a pass or fail verdict with the observations,
               model revision and tested build.

               If a required link, case, check or build is unavailable,
               or the check stops before a verdict can be reached, Syseng
               reports an inconclusive result, its cause and any available
               observations. */
        subject system : Syseng;
        actor engineer : HumanEngineer;

        objective {
            doc /* Give the engineer execution evidence for whether linked
                   implementation functions behave as their modelled actions
                   specify. */
        }
    }

    dependency implementationVerificationNeed from VerifyLinkedImplementationBehaviour
        to VerifyTheImplementation;
}
