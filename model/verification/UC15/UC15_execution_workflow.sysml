package SysengUC15VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC15Workflow::*;
    private import SysengUC15Effect::*;
    private import SysengVerificationExecution::SameSequence;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute replyTo : String;
        attribute decision : String;
        attribute effectOutcomes : String[*] ordered nonunique;
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item attempt : AttemptConditions;
        item effects : ProposedEffect[*] ordered;
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe the modeled admission decision, reply identity and ordered effect outcomes. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute replyTo : String;
        out attribute decision : String;
        out attribute effectOutcomes : String[*] ordered nonunique;
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : EnforceOperationWorkflow {
            in item :>> attempt = example.attempt;
            in item :>> effects = example.effects;
        }
        then action endScope {
            assign replyTo := exercise.replyTo;
            assign decision := exercise.decision;
            assign effectOutcomes := exercise.effectOutcomes;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if replyTo == example.expected.replyTo
                and decision == example.expected.decision
                and SameSequence(effectOutcomes, example.expected.effectOutcomes)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
