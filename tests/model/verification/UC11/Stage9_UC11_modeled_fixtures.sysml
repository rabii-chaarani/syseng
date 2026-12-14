package Stage9UC11Fixtures {
    private import SysengSystem::Syseng;
    private import ControlFunctions::*;
    private import SysengUC11Workflow::*;
    private import SysengUC11Evidence::*;
    private import SysengUC11VerificationExamples::*;

    part system : Syseng;

    item repositoryA : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "A",
            paths = (
                new PathTestEvidence(
                    path = "removed",
                    updateLinks = (
                        new TestLink(testId = "both", basis = "removed"),
                        new TestLink(testId = "update", basis = "deleted API")),
                    runLinks = (
                        new TestLink(testId = "both", basis = "deleted API"),
                        new TestLink(testId = "run", basis = "removed")),
                    updateGaps = (),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "other",
                    updateLinks = (new TestLink(testId = "both", basis = "other")),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "empty",
                    updateLinks = (),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ())),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = ()),
        changedPaths = ("removed", "other", "empty"),
        expected = new ReplyObservation(
            updateIds = ("both", "update"),
            runIds = ("both", "run"),
            updates = ("both:other", "both:removed", "update:deleted API"),
            runs = ("both:deleted API", "run:removed"),
            unresolved = (),
            updateGaps = (),
            runGaps = (),
            emptyUpdates = ("empty"),
            emptyRuns = ("empty", "other"),
            partialUpdates = false,
            partialRuns = false));

    item repositoryB : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "B",
            paths = (
                new PathTestEvidence(
                    path = "removed",
                    updateLinks = (),
                    runLinks = (new TestLink(testId = "new", basis = "replacement")),
                    updateGaps = (),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "empty",
                    updateLinks = (),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ())),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = ()),
        changedPaths = ("removed", "other", "empty"),
        expected = new ReplyObservation(
            updateIds = (),
            runIds = ("new"),
            updates = (),
            runs = ("new:replacement"),
            unresolved = ("other:path unresolved"),
            updateGaps = (),
            runGaps = (),
            emptyUpdates = ("empty", "removed"),
            emptyRuns = ("empty"),
            partialUpdates = true,
            partialRuns = true));

    item pathSubset : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "A",
            paths = (
                new PathTestEvidence(
                    path = "removed",
                    updateLinks = (
                        new TestLink(testId = "both", basis = "removed"),
                        new TestLink(testId = "update", basis = "deleted API")),
                    runLinks = (
                        new TestLink(testId = "both", basis = "deleted API"),
                        new TestLink(testId = "run", basis = "removed")),
                    updateGaps = (),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "other",
                    updateLinks = (new TestLink(testId = "both", basis = "other")),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "empty",
                    updateLinks = (),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ())),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = ()),
        changedPaths = ("other"),
        expected = new ReplyObservation(
            updateIds = ("both"),
            runIds = (),
            updates = ("both:other"),
            runs = (),
            unresolved = (),
            updateGaps = (),
            runGaps = (),
            emptyUpdates = (),
            emptyRuns = ("other"),
            partialUpdates = false,
            partialRuns = false));

    item updateGap : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "U",
            paths = (
                new PathTestEvidence(
                    path = "removed",
                    updateLinks = (new TestLink(testId = "both", basis = "removed")),
                    runLinks = (new TestLink(testId = "run", basis = "removed")),
                    updateGaps = ("missing update evidence"),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "empty",
                    updateLinks = (),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ())),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = ()),
        changedPaths = ("removed", "empty"),
        expected = new ReplyObservation(
            updateIds = ("both"),
            runIds = ("run"),
            updates = ("both:removed"),
            runs = ("run:removed"),
            unresolved = (),
            updateGaps = ("removed:missing update evidence"),
            runGaps = (),
            emptyUpdates = ("empty"),
            emptyRuns = ("empty"),
            partialUpdates = true,
            partialRuns = false));

    item runGap : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "R",
            paths = (
                new PathTestEvidence(
                    path = "removed",
                    updateLinks = (),
                    runLinks = (new TestLink(testId = "run", basis = "removed")),
                    updateGaps = (),
                    runGaps = ("run evidence timeout")),
                new PathTestEvidence(
                    path = "empty",
                    updateLinks = (),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ())),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = ()),
        changedPaths = ("removed", "empty"),
        expected = new ReplyObservation(
            updateIds = (),
            runIds = ("run"),
            updates = (),
            runs = ("run:removed"),
            unresolved = (),
            updateGaps = (),
            runGaps = ("removed:run evidence timeout"),
            emptyUpdates = ("empty", "removed"),
            emptyRuns = ("empty"),
            partialUpdates = false,
            partialRuns = true));

    item unresolvedPath : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "U",
            paths = (
                new PathTestEvidence(
                    path = "removed",
                    updateLinks = (new TestLink(testId = "both", basis = "removed")),
                    runLinks = (new TestLink(testId = "run", basis = "removed")),
                    updateGaps = ("missing update evidence"),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "empty",
                    updateLinks = (),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ())),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = ()),
        changedPaths = ("removed", "lost", "empty"),
        expected = new ReplyObservation(
            updateIds = ("both"),
            runIds = ("run"),
            updates = ("both:removed"),
            runs = ("run:removed"),
            unresolved = ("lost:path timeout"),
            updateGaps = ("removed:missing update evidence"),
            runGaps = (),
            emptyUpdates = ("empty"),
            emptyRuns = ("empty"),
            partialUpdates = true,
            partialRuns = true));

    item unavailableState : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "offline",
            paths = (),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = "state unavailable"),
        changedPaths = ("removed"),
        expected = new ReplyObservation(
            updateIds = (),
            runIds = (),
            updates = (),
            runs = (),
            unresolved = ("removed:state unavailable"),
            updateGaps = (),
            runGaps = (),
            emptyUpdates = (),
            emptyRuns = (),
            partialUpdates = true,
            partialRuns = true));

    item clarified : VerificationExample = new VerificationExample(
        repositoryState = new ChangeEvidence(
            stateId = "B",
            paths = (
                new PathTestEvidence(
                    path = "removed",
                    updateLinks = (),
                    runLinks = (new TestLink(testId = "new", basis = "replacement")),
                    updateGaps = (),
                    runGaps = ()),
                new PathTestEvidence(
                    path = "empty",
                    updateLinks = (),
                    runLinks = (),
                    updateGaps = (),
                    runGaps = ())),
            pathFailures = (new ResolutionGap(path = "lost", reason = "path timeout")),
            unavailableReason = ()),
        changedPaths = ("removed"),
        expected = new ReplyObservation(
            updateIds = (),
            runIds = ("new"),
            updates = (),
            runs = ("new:replacement"),
            unresolved = (),
            updateGaps = (),
            runGaps = (),
            emptyUpdates = ("removed"),
            emptyRuns = (),
            partialUpdates = false,
            partialRuns = false));
}
