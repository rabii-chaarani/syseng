package SysengUC11Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC11Evidence::*;
    private import SysengUC11::IdentifyTestsForChangedFiles;
    private import SysengSystem::Syseng;

    calc def GroupTestLinks {
        doc /* Collect every basis for the first test, then group the remaining tests. */
        in ref links : TestLink[*] ordered;
        attribute key : String[0..1] = if links->isEmpty() ? () else links#(1).testId;
        return ref tests : SelectedTest[*] = if links->isEmpty() ? () else
            (new SelectedTest(testId = key, bases = links->select {
                in link : TestLink; link.testId == key
            }->collect { in link : TestLink; link.basis }),
             GroupTestLinks(links->select { in link : TestLink; link.testId != key }));
    }

    calc def ExplainUnresolvedPath {
        doc /* Report the state or path failure observed during resolution. */
        in ref evidence : ChangeEvidence;
        in attribute path : String;
        ref failures : ResolutionGap[*] = evidence.pathFailures->select {
            in gap : ResolutionGap; gap.path == path
        };
        return ref explanation : ResolutionGap = new ResolutionGap(path = path, reason =
            if evidence.unavailableReason->notEmpty() ? evidence.unavailableReason else
            if failures->notEmpty() ? failures#(1).reason else "path unresolved");
    }

    action def SelectTestsForChange {
        doc /* Each invocation starts from its own repository state and submitted paths.
               Clarified requests use this same entry point. */
        in item repositoryState : ChangeEvidence;
        in attribute changedPaths : String[*];
        out item testsToUpdate : SelectedTest[*];
        out item testsToRun : SelectedTest[*];
        out item unresolvedPaths : ResolutionGap[*];
        out item updateEvidenceGaps : PathTestEvidence[*];
        out item runEvidenceGaps : PathTestEvidence[*];
        out attribute establishedEmptyUpdates : String[*];
        out attribute establishedEmptyRuns : String[*];
        out attribute updatesIncomplete : Boolean;
        out attribute runsIncomplete : Boolean;
        ref resolved : PathTestEvidence[*];

        first start;
        then action resolvePaths {
            assign resolved := if repositoryState.unavailableReason->notEmpty() ? () else repositoryState.paths->select {
                in record : PathTestEvidence; changedPaths->includes(record.path)
            };
            assign unresolvedPaths := changedPaths->select {
                in path : String; not resolved->exists {
                    in record : PathTestEvidence; record.path == path
                }
            }->collect { in path : String; ExplainUnresolvedPath(repositoryState, path) };
        }
        then action assessUpdates {
            assign testsToUpdate := GroupTestLinks(resolved.updateLinks);
            assign updateEvidenceGaps := resolved->select {
                in record : PathTestEvidence; record.updateGaps->notEmpty()
            };
            assign establishedEmptyUpdates := resolved->select {
                in record : PathTestEvidence; record.updateGaps->isEmpty() and record.updateLinks->isEmpty()
            }->collect { in record : PathTestEvidence; record.path };
        }
        then action assessRuns {
            assign testsToRun := GroupTestLinks(resolved.runLinks);
            assign runEvidenceGaps := resolved->select {
                in record : PathTestEvidence; record.runGaps->notEmpty()
            };
            assign establishedEmptyRuns := resolved->select {
                in record : PathTestEvidence; record.runGaps->isEmpty() and record.runLinks->isEmpty()
            }->collect { in record : PathTestEvidence; record.path };
        }
        then action returnSelections {
            assign updatesIncomplete := unresolvedPaths->notEmpty() or updateEvidenceGaps->notEmpty();
            assign runsIncomplete := unresolvedPaths->notEmpty() or runEvidenceGaps->notEmpty();
        }
        then done;
    }

    part syseng : Syseng { perform action selectTests : SelectTestsForChange; }
    dependency useCaseTrace from SelectTestsForChange to IdentifyTestsForChangedFiles;
}
