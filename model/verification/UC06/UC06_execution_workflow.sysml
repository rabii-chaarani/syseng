package SysengUC06VerificationExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC06Workflow::*;
    private import SysengUC06Evidence::*;
    private import SysengVerificationExecution::SameIdentifiers;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute actions : String[*];
        attribute outcomes : String[*];
        attribute functions : String[*];
        attribute gaps : String[*];
        attribute clarification : String[*];
        attribute observation : String[*];
        attribute expectedBehaviour : String[*];
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item request : InvestigationRequest;
        item features : FeatureEvidence[*];
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe scoped feature evidence and clarification without assuming source inspection occurred. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute actions : String[*];
        out attribute outcomes : String[*];
        out attribute functions : String[*];
        out attribute gaps : String[*];
        out attribute clarification : String[*];
        out attribute observation : String[*];
        out attribute expectedBehaviour : String[*];
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : InvestigateFeatureWorkflow {
            in item :>> request = example.request;
            in item :>> features = example.features;
        }
        then action endScope {
            assign actions := if exercise.context->notEmpty() ? exercise.context.actions else ();
            assign outcomes := if exercise.context->notEmpty() ? exercise.context.outcomes else ();
            assign functions := if exercise.context->notEmpty() ? exercise.context.functions else ();
            assign gaps := if exercise.context->notEmpty() ? exercise.context.gaps else ();
            assign clarification := exercise.clarification;
            assign observation := if exercise.context->notEmpty() ? exercise.context.comparisons.observation else ();
            assign expectedBehaviour := if exercise.context->notEmpty() ? exercise.context.comparisons.expected else ();
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if SameIdentifiers(actions, example.expected.actions)
                and SameIdentifiers(outcomes, example.expected.outcomes)
                and SameIdentifiers(functions, example.expected.functions)
                and SameIdentifiers(gaps, example.expected.gaps)
                and SameIdentifiers(clarification, example.expected.clarification)
                and SameIdentifiers(observation, example.expected.observation)
                and SameIdentifiers(expectedBehaviour, example.expected.expectedBehaviour)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
