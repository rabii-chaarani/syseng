package SysengUC01Capture {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengDesignTypes::DesignInput;

    item def UC01NeedsInformation {
        doc /* Each ordered need has one outcome and rationale at the same index. */
        attribute problemContext : String[0..1];
        attribute affectedStakeholders : String[0..*] ordered;
        attribute desiredOutcomes : String[0..*] ordered;
        attribute rationale : String[0..*] ordered;
        attribute examples : String[0..*] ordered;
        attribute signsOfSuccess : String[0..*] ordered;
        attribute knownConstraints : String[0..*] ordered;
        attribute openQuestions : String[0..*] ordered;
    }

    item def UC01CapturedNeeds {
        doc /* The engineer's problem and answers carried into the first draft. */
        item statement : DesignInput;
        item answers : UC01NeedsInformation;
    }

    action def CaptureNeeds {
        doc /* Starts the needs interview and captures a complete set of answers. */
        in item problem : DesignInput[0..1] default = ();
        in item needs : UC01NeedsInformation[0..1] default = ();
        out attribute interviewStarted : Boolean = false;
        out item captured : UC01CapturedNeeds[0..1] = ();

        first start;
        then action inspectProblem {
            assign interviewStarted := problem->exists {
                in given : DesignInput;
                not given.text->isEmpty() and given.text != ""
            };
        }
        then decide interviewRoute;
        if interviewStarted then needsRoute;
        else requestProblem;

        decide needsRoute;
        if needs->exists {
            in given : UC01NeedsInformation;
            not given.problemContext->isEmpty() and given.problemContext != "" and
            not given.affectedStakeholders->isEmpty() and given.affectedStakeholders->forAll {
                in stakeholderName : String;
                stakeholderName != ""
            } and not given.desiredOutcomes->isEmpty() and
            given.desiredOutcomes->size() == given.rationale->size() and
            given.desiredOutcomes->forAll { in outcomeText : String; outcomeText != "" } and
            given.rationale->forAll { in reasonText : String; reasonText != "" }
        } then captureRequiredInformation;
        else requestMissingInformation;

        action captureRequiredInformation {
            assign captured := new UC01CapturedNeeds(statement = problem, answers = needs);
        } then done;
        action requestMissingInformation; then done;
        action requestProblem; then done;
    }

    action def SelectStageOrder {
        doc /* Selects the engineer's project order or the R-UC01-04 default. */
        in attribute projectOrder : String[0..*] ordered default = ();
        out attribute effectiveOrder : String[0..*] ordered = ();

        first start;
        then action selectOrder {
            assign effectiveOrder := if projectOrder->isEmpty() ?
                ("Needs", "Use cases", "Requirements and verification planning",
                 "Behaviour, architecture and interfaces", "Completed verification cases",
                 "Final validation") else projectOrder;
        }
        then done;
    }
}
