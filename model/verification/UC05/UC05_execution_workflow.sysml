package SysengUC05VerificationExecution {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC05Workflow::*;
    private import SysengUC05Evidence::*;
    private import SysengUC05VerificationEvidence::*;
    private import SysengWorkflowContracts::SourceFile;

    item def ExpectedReply :> ExpectedSourceGenerationResult {
        doc /* Expected outcome of one UC05 modeled verification example. */
    }

    item def VerificationExample {
        doc /* Request, controlled emitter observation and independent expectations. */
        item request : SourceRequest;
        item emission : SourceEmission[0..1];
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe the modeled source-generation reply under supplied provider evidence. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute returnedFiles : String[*];
        out attribute remainingImplementation : String[*];
        out attribute affectedParts : String[*];
        out attribute unresolvedDependencies : String[*];
        out attribute blockers : String[*];
        out attribute replyLanguage : String[*];
        out attribute incomplete : Boolean;
        out item files : SourceFile[*] ordered;
        out attribute executionFault : String[0..1];
        out attribute captureComplete : Boolean;
        ref item observedReply : GenerationReply;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : GenerateSourceCodeWorkflow {
            in item :>> request = example.request;
            in item :>> emission = example.emission;
        }
        then action endScope {
            assign observedReply := if exercise.reply->notEmpty() ? exercise.reply else new GenerationReply();
            assign files := exercise.files;
            assign executionFault := exercise.executionFault;
            assign returnedFiles := observedReply.returnedFiles;
            assign remainingImplementation := observedReply.remainingImplementation;
            assign affectedParts := observedReply.affectedParts;
            assign unresolvedDependencies := observedReply.unresolvedDependencies;
            assign blockers := observedReply.blockers;
            assign replyLanguage := observedReply.replyLanguage;
            assign incomplete := observedReply.incomplete;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if MatchesSourceGenerationResult(example.expected, exercise.reply, files, executionFault)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
