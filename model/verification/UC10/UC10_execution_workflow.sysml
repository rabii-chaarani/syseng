package SysengUC10VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC10Workflow::*;
    private import SysengUC10Attempt::*;
    private import SysengUC10Evidence::*;
    private import SysengVerificationExecution::SameIdentifiers;
    private import SysengVerificationExecution::SameSequence;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute replyVerdict : String;
        attribute observations : String[*] ordered nonunique;
        attribute cause : String[*];
        attribute modelRevision : String[*];
        attribute testedBuild : String[*];
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        attribute selectedBehaviour : String;
        attribute selectedCase : String;
        item resolutions : ResolutionEvidence[1..*];
        item runner : RunnerEvidence;
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe model dispatch and the precise reply attributed to one selected execution. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute replyVerdict : String;
        out attribute observations : String[*] ordered nonunique;
        out attribute cause : String[*];
        out attribute modelRevision : String[*];
        out attribute testedBuild : String[*];
        out attribute captureComplete : Boolean;
        out attribute captureStarted : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope { assign captureStarted := true; }
        then action exercise : VerifyLinkedBehaviourWorkflow {
            in attribute :>> selectedBehaviour = example.selectedBehaviour;
            in attribute :>> selectedCase = example.selectedCase;
            in item :>> resolutions = example.resolutions;
            in item :>> runner = example.runner;
        }
        then action endScope {
            assign replyVerdict := if exercise.reply.verdict == VerificationVerdict::passed ? "passed"
                else if exercise.reply.verdict == VerificationVerdict::failed ? "failed" else "inconclusive";
            assign observations := exercise.reply.observations;
            assign cause := exercise.reply.cause;
            assign modelRevision := exercise.reply.modelRevision;
            assign testedBuild := exercise.reply.testedBuild;
            assign captureComplete := captureStarted;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if replyVerdict == example.expected.replyVerdict
                and SameSequence(observations, example.expected.observations)
                and SameIdentifiers(cause, example.expected.cause)
                and SameIdentifiers(modelRevision, example.expected.modelRevision)
                and SameIdentifiers(testedBuild, example.expected.testedBuild)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
