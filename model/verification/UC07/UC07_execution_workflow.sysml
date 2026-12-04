package SysengUC07VerificationExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC07Workflow::*;
    private import SysengUC07VerificationExamples::*;
    private import SysengUC07VerificationExecutionComparison::RepliesMatch;

    abstract analysis def ExerciseWorkflow {
        doc /* Observe the selected model review, retained material, blocker and explicit gaps. */
        subject system : Syseng;
        in item example : VerificationExample;
        out item observedReply : ReplyObservation;
        out attribute observedMaterial : Boolean;
        out attribute observedBlocker : String[*];
        out attribute observedDesignGaps : String[*];
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : ReviewExistingDesignWorkflow {
            in item :>> selected = example.selected;
        }
        then action endScope {
            assign observedReply := new ReplyObservation(
                hasReview = exercise.material->notEmpty(),
                architecture = if exercise.material->notEmpty() ? exercise.material.architecture else (),
                interfaces = if exercise.material->notEmpty() ? exercise.material.interfaces else (),
                needs = if exercise.material->notEmpty() ? exercise.material.needs else (),
                requirements = if exercise.material->notEmpty() ? exercise.material.requirements else (),
                constraints = if exercise.material->notEmpty() ? exercise.material.constraints else (),
                establishedLinks = if exercise.material->notEmpty() ? exercise.material.establishedLinks else (),
                reason = exercise.blocker,
                designGaps = exercise.missingDesign,
                linkGaps = exercise.missingLinks);
            assign observedMaterial := observedReply.hasReview;
            assign observedBlocker := observedReply.reason;
            assign observedDesignGaps := observedReply.designGaps;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if RepliesMatch(observedReply, example.expected)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
