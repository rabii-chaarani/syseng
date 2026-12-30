package UC11Trace {
        private import ScalarValues::*;
        private import ControlFunctions::*;
        private import SysengUC11Workflow::*;
        private import SysengUC11Evidence::*;
        action exercise {
    out attribute uIds0 : String[*];
out attribute u0 : String[*];
out attribute rIds0 : String[*];
out attribute r0 : String[*];
out attribute unresolved0 : String[*];
out attribute updateGaps0 : String[*];
out attribute runGaps0 : String[*];
out attribute emptyUpdates0 : String[*];
out attribute emptyRuns0 : String[*];
out attribute partialUpdates0 : Boolean;
out attribute partialRuns0 : Boolean;
out attribute uIds1 : String[*];
out attribute u1 : String[*];
out attribute rIds1 : String[*];
out attribute r1 : String[*];
out attribute unresolved1 : String[*];
out attribute updateGaps1 : String[*];
out attribute runGaps1 : String[*];
out attribute emptyUpdates1 : String[*];
out attribute emptyRuns1 : String[*];
out attribute partialUpdates1 : Boolean;
out attribute partialRuns1 : Boolean;
out attribute uIds2 : String[*];
out attribute u2 : String[*];
out attribute rIds2 : String[*];
out attribute r2 : String[*];
out attribute unresolved2 : String[*];
out attribute updateGaps2 : String[*];
out attribute runGaps2 : String[*];
out attribute emptyUpdates2 : String[*];
out attribute emptyRuns2 : String[*];
out attribute partialUpdates2 : Boolean;
out attribute partialRuns2 : Boolean;
out attribute uIds3 : String[*];
out attribute u3 : String[*];
out attribute rIds3 : String[*];
out attribute r3 : String[*];
out attribute unresolved3 : String[*];
out attribute updateGaps3 : String[*];
out attribute runGaps3 : String[*];
out attribute emptyUpdates3 : String[*];
out attribute emptyRuns3 : String[*];
out attribute partialUpdates3 : Boolean;
out attribute partialRuns3 : Boolean;
out attribute uIds4 : String[*];
out attribute u4 : String[*];
out attribute rIds4 : String[*];
out attribute r4 : String[*];
out attribute unresolved4 : String[*];
out attribute updateGaps4 : String[*];
out attribute runGaps4 : String[*];
out attribute emptyUpdates4 : String[*];
out attribute emptyRuns4 : String[*];
out attribute partialUpdates4 : Boolean;
out attribute partialRuns4 : Boolean;
out attribute uIds5 : String[*];
out attribute u5 : String[*];
out attribute rIds5 : String[*];
out attribute r5 : String[*];
out attribute unresolved5 : String[*];
out attribute updateGaps5 : String[*];
out attribute runGaps5 : String[*];
out attribute emptyUpdates5 : String[*];
out attribute emptyRuns5 : String[*];
out attribute partialUpdates5 : Boolean;
out attribute partialRuns5 : Boolean;
out attribute uIds6 : String[*];
out attribute u6 : String[*];
out attribute rIds6 : String[*];
out attribute r6 : String[*];
out attribute unresolved6 : String[*];
out attribute updateGaps6 : String[*];
out attribute runGaps6 : String[*];
out attribute emptyUpdates6 : String[*];
out attribute emptyRuns6 : String[*];
out attribute partialUpdates6 : Boolean;
out attribute partialRuns6 : Boolean;
out attribute uIds7 : String[*];
out attribute u7 : String[*];
out attribute rIds7 : String[*];
out attribute r7 : String[*];
out attribute unresolved7 : String[*];
out attribute updateGaps7 : String[*];
out attribute runGaps7 : String[*];
out attribute emptyUpdates7 : String[*];
out attribute emptyRuns7 : String[*];
out attribute partialUpdates7 : Boolean;
out attribute partialRuns7 : Boolean;
first start;
then action call0 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "A", paths = (new PathTestEvidence(path = "removed", updateLinks = (new TestLink(testId = "both", basis = "removed"), new TestLink(testId = "update", basis = "deleted API")), runLinks = (new TestLink(testId = "both", basis = "deleted API"), new TestLink(testId = "run", basis = "removed")), updateGaps = (), runGaps = ()), new PathTestEvidence(path = "other", updateLinks = (new TestLink(testId = "both", basis = "other")), runLinks = (), updateGaps = (), runGaps = ()), new PathTestEvidence(path = "empty", updateLinks = (), runLinks = (), updateGaps = (), runGaps = ())), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = ()); in attribute :>> changedPaths = ("removed", "other", "empty"); }
then action inspect0 { assign uIds0 := call0.testsToUpdate.testId; assign u0 := call0.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds0 := call0.testsToRun.testId; assign r0 := call0.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved0 := call0.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps0 := call0.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps0 := call0.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates0 := call0.establishedEmptyUpdates; assign emptyRuns0 := call0.establishedEmptyRuns; assign partialUpdates0 := call0.updatesIncomplete; assign partialRuns0 := call0.runsIncomplete; }
then action call1 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "B", paths = (new PathTestEvidence(path = "removed", updateLinks = (), runLinks = (new TestLink(testId = "new", basis = "replacement")), updateGaps = (), runGaps = ()), new PathTestEvidence(path = "empty", updateLinks = (), runLinks = (), updateGaps = (), runGaps = ())), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = ()); in attribute :>> changedPaths = ("removed", "other", "empty"); }
then action inspect1 { assign uIds1 := call1.testsToUpdate.testId; assign u1 := call1.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds1 := call1.testsToRun.testId; assign r1 := call1.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved1 := call1.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps1 := call1.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps1 := call1.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates1 := call1.establishedEmptyUpdates; assign emptyRuns1 := call1.establishedEmptyRuns; assign partialUpdates1 := call1.updatesIncomplete; assign partialRuns1 := call1.runsIncomplete; }
then action call2 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "A", paths = (new PathTestEvidence(path = "removed", updateLinks = (new TestLink(testId = "both", basis = "removed"), new TestLink(testId = "update", basis = "deleted API")), runLinks = (new TestLink(testId = "both", basis = "deleted API"), new TestLink(testId = "run", basis = "removed")), updateGaps = (), runGaps = ()), new PathTestEvidence(path = "other", updateLinks = (new TestLink(testId = "both", basis = "other")), runLinks = (), updateGaps = (), runGaps = ()), new PathTestEvidence(path = "empty", updateLinks = (), runLinks = (), updateGaps = (), runGaps = ())), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = ()); in attribute :>> changedPaths = ("other"); }
then action inspect2 { assign uIds2 := call2.testsToUpdate.testId; assign u2 := call2.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds2 := call2.testsToRun.testId; assign r2 := call2.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved2 := call2.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps2 := call2.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps2 := call2.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates2 := call2.establishedEmptyUpdates; assign emptyRuns2 := call2.establishedEmptyRuns; assign partialUpdates2 := call2.updatesIncomplete; assign partialRuns2 := call2.runsIncomplete; }
then action call3 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "U", paths = (new PathTestEvidence(path = "removed", updateLinks = (new TestLink(testId = "both", basis = "removed")), runLinks = (new TestLink(testId = "run", basis = "removed")), updateGaps = ("missing update evidence"), runGaps = ()), new PathTestEvidence(path = "empty", updateLinks = (), runLinks = (), updateGaps = (), runGaps = ())), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = ()); in attribute :>> changedPaths = ("removed", "empty"); }
then action inspect3 { assign uIds3 := call3.testsToUpdate.testId; assign u3 := call3.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds3 := call3.testsToRun.testId; assign r3 := call3.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved3 := call3.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps3 := call3.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps3 := call3.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates3 := call3.establishedEmptyUpdates; assign emptyRuns3 := call3.establishedEmptyRuns; assign partialUpdates3 := call3.updatesIncomplete; assign partialRuns3 := call3.runsIncomplete; }
then action call4 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "R", paths = (new PathTestEvidence(path = "removed", updateLinks = (), runLinks = (new TestLink(testId = "run", basis = "removed")), updateGaps = (), runGaps = ("run evidence timeout")), new PathTestEvidence(path = "empty", updateLinks = (), runLinks = (), updateGaps = (), runGaps = ())), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = ()); in attribute :>> changedPaths = ("removed", "empty"); }
then action inspect4 { assign uIds4 := call4.testsToUpdate.testId; assign u4 := call4.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds4 := call4.testsToRun.testId; assign r4 := call4.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved4 := call4.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps4 := call4.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps4 := call4.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates4 := call4.establishedEmptyUpdates; assign emptyRuns4 := call4.establishedEmptyRuns; assign partialUpdates4 := call4.updatesIncomplete; assign partialRuns4 := call4.runsIncomplete; }
then action call5 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "U", paths = (new PathTestEvidence(path = "removed", updateLinks = (new TestLink(testId = "both", basis = "removed")), runLinks = (new TestLink(testId = "run", basis = "removed")), updateGaps = ("missing update evidence"), runGaps = ()), new PathTestEvidence(path = "empty", updateLinks = (), runLinks = (), updateGaps = (), runGaps = ())), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = ()); in attribute :>> changedPaths = ("removed", "lost", "empty"); }
then action inspect5 { assign uIds5 := call5.testsToUpdate.testId; assign u5 := call5.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds5 := call5.testsToRun.testId; assign r5 := call5.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved5 := call5.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps5 := call5.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps5 := call5.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates5 := call5.establishedEmptyUpdates; assign emptyRuns5 := call5.establishedEmptyRuns; assign partialUpdates5 := call5.updatesIncomplete; assign partialRuns5 := call5.runsIncomplete; }
then action call6 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "offline", paths = (), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = "state unavailable"); in attribute :>> changedPaths = ("removed"); }
then action inspect6 { assign uIds6 := call6.testsToUpdate.testId; assign u6 := call6.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds6 := call6.testsToRun.testId; assign r6 := call6.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved6 := call6.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps6 := call6.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps6 := call6.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates6 := call6.establishedEmptyUpdates; assign emptyRuns6 := call6.establishedEmptyRuns; assign partialUpdates6 := call6.updatesIncomplete; assign partialRuns6 := call6.runsIncomplete; }
then action call7 : SelectTestsForChange { in item :>> repositoryState = new ChangeEvidence(stateId = "B", paths = (new PathTestEvidence(path = "removed", updateLinks = (), runLinks = (new TestLink(testId = "new", basis = "replacement")), updateGaps = (), runGaps = ()), new PathTestEvidence(path = "empty", updateLinks = (), runLinks = (), updateGaps = (), runGaps = ())), pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")), unavailableReason = ()); in attribute :>> changedPaths = ("removed"); }
then action inspect7 { assign uIds7 := call7.testsToUpdate.testId; assign u7 := call7.testsToUpdate->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign rIds7 := call7.testsToRun.testId; assign r7 := call7.testsToRun->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }; assign unresolved7 := call7.unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }; assign updateGaps7 := call7.updateEvidenceGaps->collect { in p : PathTestEvidence; p.updateGaps->collect { in g : String; p.path + ":" + g } }; assign runGaps7 := call7.runEvidenceGaps->collect { in p : PathTestEvidence; p.runGaps->collect { in g : String; p.path + ":" + g } }; assign emptyUpdates7 := call7.establishedEmptyUpdates; assign emptyRuns7 := call7.establishedEmptyRuns; assign partialUpdates7 := call7.updatesIncomplete; assign partialRuns7 := call7.runsIncomplete; }
then done;
}
}