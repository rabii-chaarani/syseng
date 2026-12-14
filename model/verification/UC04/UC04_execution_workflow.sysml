package SysengUC04VerificationExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC04Workflow::*;
    private import SysengVerificationExecution::SameIdentifiers;
    private import SysengVerificationExecution::SameSequence;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute hasScaffold : Boolean;
        attribute reason : String[*];
        attribute count : Integer;
        attribute segments : String[*] ordered nonunique;
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item submitted : ScaffoldSubmission;
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe scaffold blockers and the result of a corrected submission. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute hasScaffold : Boolean;
        out attribute reason : String[*];
        out attribute count : Integer;
        out attribute segments : String[*] ordered nonunique;
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : GenerateRepositoryScaffoldWorkflow {
            in item :>> submitted = example.submitted;
        }
        then action endScope {
            assign hasScaffold := exercise.scaffold->notEmpty();
            assign reason := exercise.blocker;
            assign count := if hasScaffold ? exercise.scaffold.directories->size() else 0;
            assign segments := if hasScaffold ? exercise.scaffold.directories.segments else ();
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if hasScaffold == example.expected.hasScaffold
                and SameIdentifiers(reason, example.expected.reason)
                and count == example.expected.count
                and SameSequence(segments, example.expected.segments)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
