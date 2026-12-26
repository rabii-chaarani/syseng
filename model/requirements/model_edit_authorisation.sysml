package SysengModelEditRequirements {
    private import SysengSystem::Syseng;
    private import SysengNeeds::EnforceEngineerDefinedAuthorisationRules;
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;

    // Retain the original identifier for existing verification and UC03 links.
    requirement <'R-UC01-11'> enforceAgentEditAuthorisation {
        doc /* Before writing an agent-proposed edit to the working model,
               syseng shall evaluate the human engineer's authorisation rules
               for the affected model elements and proposed modelling patterns.
               A write requires an applicable allow rule. For each matching
               prohibition, the engineer must have defined an explicit
               exception to that prohibition that applies to the edit.
               Syseng shall report denials to the agent and leave the
               working model unchanged. */
        subject system : Syseng;

        in attribute hasApplicableAllowRule : Boolean;
        in attribute matchingProhibitions : String[*] ordered {
            doc /* Identifiers of the prohibitions that match this edit. */
        }
        in attribute exceptedProhibitions : String[*] ordered {
            doc /* Identifiers of prohibitions covered by an engineer-defined
                   exception that applies to this edit. */
        }
        in attribute workingModelChanged : Boolean;

        require constraint modelChangeRequiresPermission {
            not workingModelChanged or (hasApplicableAllowRule and matchingProhibitions->forAll {
                in prohibitionId : String;
                exceptedProhibitions->includes(prohibitionId)
            })
        }
    }

    dependency editAuthorisationNeed from enforceAgentEditAuthorisation
        to EnforceEngineerDefinedAuthorisationRules;
}
