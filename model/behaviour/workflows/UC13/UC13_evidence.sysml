package SysengUC13Evidence {
    private import ScalarValues::*;

    item def EditIntent {
        doc /* Each role describes one definition that the requested change
               requires editing. Open questions record unresolved intent. */
        attribute requiredRoles : String[*];
        attribute openQuestions : String[*];
    }
    item def EditEvidence {
        doc /* A repository-state observation supporting this definition for
               the edit role. Merely affected definitions provide no such link. */
        attribute editRole : String;
        attribute qualifiedName : String;
        attribute location : String;
        attribute relevance : String;
    }
}
