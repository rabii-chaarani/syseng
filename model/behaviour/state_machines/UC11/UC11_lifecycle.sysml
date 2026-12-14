package SysengUC11Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC11Evidence::*;
    private import SysengUC11Workflow::SelectTestsForChange;

    private import SysengUC11Reply::SelectionReply;

    state def UC11InvocationLifecycle {
        doc /* Each submission occurrence starts an independent evaluation, including
               a clarification or another submission with identical inputs. */
        in item submittedState : ChangeEvidence;
        in attribute submittedPaths : String[*];
        ref item retainedReply : SelectionReply[0..1];

        entry; then evaluating;
        state evaluating {
            entry action evaluate {
                first start;
                then action run : SelectTestsForChange {
                    in item :>> repositoryState = submittedState;
                    in attribute :>> changedPaths = submittedPaths;
                }
                then action retainReply {
                    assign retainedReply := new SelectionReply(
                        testsToUpdate = run.testsToUpdate,
                        testsToRun = run.testsToRun,
                        unresolvedPaths = run.unresolvedPaths,
                        updateEvidenceGaps = run.updateEvidenceGaps,
                        runEvidenceGaps = run.runEvidenceGaps,
                        establishedEmptyUpdates = run.establishedEmptyUpdates,
                        establishedEmptyRuns = run.establishedEmptyRuns,
                        updatesIncomplete = run.updatesIncomplete,
                        runsIncomplete = run.runsIncomplete);
                }
                then done;
            }
        }
        transition complete first evaluating
            if retainedReply->notEmpty() and not retainedReply.updatesIncomplete
                and not retainedReply.runsIncomplete then returnedComplete;
        transition partial first evaluating
            if retainedReply->notEmpty() and (retainedReply.updatesIncomplete
                or retainedReply.runsIncomplete) then returnedPartial;

        state returnedComplete;
        state returnedPartial;
    }

    dependency from UC11InvocationLifecycle::complete to SysengUC11Verification::VerifyChangedFileTestSelections;
    dependency from UC11InvocationLifecycle::partial to SysengUC11Verification::VerifyTestSelectionGapsAndRetention;
}
