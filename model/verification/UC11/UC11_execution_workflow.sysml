package SysengUC11VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC11VerificationProjection::*;
    private import SysengUC11Workflow::*;
    private import SysengUC11VerificationExamples::*;
    private import SysengUC11VerificationExecutionComparison::RepliesMatch;

    abstract analysis def ExerciseWorkflow {
        doc /* Compare selected tests and their basis against the supplied repository facts. */
        subject system : Syseng;
        in item example : VerificationExample;
        out item observedReply : ReplyObservation;
        out attribute observedUpdateIds : String[*];
        out attribute observedRunIds : String[*];
        out attribute observedPathGaps : String[*];
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : SelectTestsForChange {
            in item :>> repositoryState = example.repositoryState;
            in attribute :>> changedPaths = example.changedPaths;
        }
        then action endScope {
            assign observedReply := new ReplyObservation(
                updateIds = exercise.testsToUpdate.testId,
                runIds = exercise.testsToRun.testId,
                updates = SelectionBases(exercise.testsToUpdate),
                runs = SelectionBases(exercise.testsToRun),
                unresolved = UnresolvedDetails(exercise.unresolvedPaths),
                updateGaps = EvidenceGapDetails(exercise.updateEvidenceGaps, true),
                runGaps = EvidenceGapDetails(exercise.runEvidenceGaps, false),
                emptyUpdates = exercise.establishedEmptyUpdates,
                emptyRuns = exercise.establishedEmptyRuns,
                partialUpdates = exercise.updatesIncomplete,
                partialRuns = exercise.runsIncomplete);
            assign observedUpdateIds := observedReply.updateIds;
            assign observedRunIds := observedReply.runIds;
            assign observedPathGaps := observedReply.unresolved;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if RepliesMatch(observedReply, example.expected)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
