package SysengUC05VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC05Workflow::*;
    private import SysengUC05Evidence::*;
    private import SysengVerificationExecution::SameIdentifiers;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute returnedFiles : String[*];
        attribute remainingImplementation : String[*];
        attribute affectedParts : String[*];
        attribute unresolvedDependencies : String[*];
        attribute blockers : String[*];
        attribute replyLanguage : String[*];
        attribute incomplete : Boolean;
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item request : SourceRequest;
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
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : GenerateSourceCodeWorkflow {
            in item :>> request = example.request;
        }
        then action endScope {
            assign returnedFiles := exercise.reply.returnedFiles;
            assign remainingImplementation := exercise.reply.remainingImplementation;
            assign affectedParts := exercise.reply.affectedParts;
            assign unresolvedDependencies := exercise.reply.unresolvedDependencies;
            assign blockers := exercise.reply.blockers;
            assign replyLanguage := exercise.reply.replyLanguage;
            assign incomplete := exercise.reply.incomplete;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if SameIdentifiers(returnedFiles, example.expected.returnedFiles)
                and SameIdentifiers(remainingImplementation, example.expected.remainingImplementation)
                and SameIdentifiers(affectedParts, example.expected.affectedParts)
                and SameIdentifiers(unresolvedDependencies, example.expected.unresolvedDependencies)
                and SameIdentifiers(blockers, example.expected.blockers)
                and SameIdentifiers(replyLanguage, example.expected.replyLanguage)
                and incomplete == example.expected.incomplete
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
