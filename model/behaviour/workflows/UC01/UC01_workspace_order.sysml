package SysengUC01WorkspaceOrder {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::UC01Outcome;

    attribute workspacePoints : String[15] ordered =
        ("Needs", "Use cases", "Requirements", "Verification cases",
         "Workflow order", "Model workflow state machine", "Architecture",
         "Interfaces", "Tech Stack proposal for Architecture", "Focused analysis case",
         "Completed verification cases", "Scenario agreement", "Final validation",
         "Planning Implementation", "Implementation") {
        doc /* Display Needs as Stakeholder needs. Behaviour contains points
               five and six. Scenario agreement belongs to final validation.
               The last two points apply to delivery of a validated design. */
    }

    calc def StageReady {
        doc /* Design Control supplies the ordered prefix of accepted decisions
               still valid for the same project and revision. A selected point
               requires human approval. Others require automatic acceptance.
               A plan must name the exact current target before any work. */
        in attribute point : String;
        in attribute accepted : String[*] ordered nonunique;
        in attribute validationCurrent : Boolean;
        in attribute savedPlanCurrent : Boolean;
        in attribute targetAuthorised : Boolean;
        attribute index : Integer = accepted->size() + 1;
        return attribute ready : Boolean =
            if index > workspacePoints->size() ? false else
            workspacePoints#(index) == point and
            accepted->forAll { in prior : String; workspacePoints->includes(prior) } and
            SysengUC01Ledger::DistinctText(accepted) and
            PrefixMatches(accepted, 1) and
            (index <= 13 or validationCurrent) and
            (point != "Implementation" or (savedPlanCurrent and targetAuthorised));
    }

    private calc def PrefixMatches {
        doc /* Preserve the accepted order including both Behaviour steps. */
        in attribute accepted : String[*] ordered nonunique;
        in attribute i : Integer;
        return attribute matched : Boolean =
            if i > accepted->size() ? true else
            accepted#(i) == workspacePoints#(i) and PrefixMatches(accepted, i + 1);
    }

    calc def ImplementationComplete {
        doc /* A passing test verdict must cover the delivered revision. */
        in attribute currentPlan : Boolean;
        in attribute testedRevision : String;
        in attribute deliveredRevision : String;
        in attribute tests : UC01Outcome;
        return attribute complete : Boolean = currentPlan and testedRevision != "" and
            testedRevision == deliveredRevision and tests == UC01Outcome::accepted;
    }

    dependency planning from StageReady to SysengUC02Workflow::GenerateImplementationPlanWorkflow;
    dependency orderVerification from StageReady, ImplementationComplete to
        SysengUC01Verification::VerifyStageSequence;
}
