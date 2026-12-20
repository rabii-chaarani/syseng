package SysengUC08VerificationExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC08Exercise::ScenarioRequest;
    private import SysengUC08Workflow::ExerciseScenarioWorkflow;
    private import SysengVerificationExecution::SameIdentifiers;
    private import SysengVerificationExecution::SameSequence;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute reason : String[*];
        attribute hasEvidence : Boolean;
        attribute actions : String[*] ordered nonunique;
        attribute states : String[*] ordered nonunique;
        attribute outputs : String[*] ordered nonunique;
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item request : ScenarioRequest;
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe scenario admission and retained runner observations at the modeled boundary. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute reason : String[*];
        out attribute hasEvidence : Boolean;
        out attribute actions : String[*] ordered nonunique;
        out attribute states : String[*] ordered nonunique;
        out attribute outputs : String[*] ordered nonunique;
        out attribute captureComplete : Boolean;
        out attribute captureStarted : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope { assign captureStarted := true; }
        then action exercise : ExerciseScenarioWorkflow {
            in item :>> request = example.request;
        }
        then action endScope {
            assign reason := exercise.reason;
            assign hasEvidence := exercise.observations->notEmpty();
            assign actions := if hasEvidence ? exercise.observations.actionOrder else ();
            assign states := if hasEvidence ? exercise.observations.stateChanges else ();
            assign outputs := if hasEvidence ? exercise.observations.outputs else ();
            assign captureComplete := captureStarted;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if SameIdentifiers(reason, example.expected.reason)
                and hasEvidence == example.expected.hasEvidence
                and SameSequence(actions, example.expected.actions)
                and SameSequence(states, example.expected.states)
                and SameSequence(outputs, example.expected.outputs)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
