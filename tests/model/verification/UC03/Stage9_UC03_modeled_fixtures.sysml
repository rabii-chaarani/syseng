package Stage9UC03Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC03Workflow::*;
    private import SysengUC03Structure::*;
    private import SysengUC03VerificationExamples::*;
    private import SysengUC03VerificationRetry::RetryExample;

    part system : Syseng;

    item setupUnreadable : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = false,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unreadable model"),
            selection = (),
            categories = (),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupUnmatched : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Other",
                    folders = new CategoryEvidence(complete = false, entries = ()),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Unknown",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("no matching component"),
            selection = ("Unknown"),
            categories = (),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupCorrectedSelection : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Other",
                    folders = new CategoryEvidence(complete = false, entries = ()),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = true,
            hasFailure = false,
            why = (),
            selection = (),
            categories = (),
            correctUse = true,
            folders = ("src", "tests"),
            modules = ("Core"),
            internalParts = ("Worker"),
            interfaces = (),
            dependencies = ("Base")));

    item setupAmbiguous : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("multiple matching components"),
            selection = ("Core"),
            categories = (),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupCorrectedModel : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Other",
                    folders = new CategoryEvidence(complete = false, entries = ()),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = true,
            hasFailure = false,
            why = (),
            selection = (),
            categories = (),
            correctUse = true,
            folders = ("src", "tests"),
            modules = ("Core"),
            internalParts = ("Worker"),
            interfaces = (),
            dependencies = ("Base")));

    item setupMissingFolders : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = false, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("folders"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupMissingModules : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = false, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("modules"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupMissingParts : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = false, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("internal parts"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupMissingInterfaces : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = false, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("interfaces"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupMissingDependencies : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = false, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("dependencies"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupCombinedGaps : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = false, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = false, entries = ())))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("folders", "dependencies"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupNewGap : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = false, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = false, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::setup,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("folders", "modules"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonUnreadable : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = false,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unreadable model"),
            selection = (),
            categories = (),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonUnmatched : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Other",
                    folders = new CategoryEvidence(complete = false, entries = ()),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Unknown",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("no matching component"),
            selection = ("Unknown"),
            categories = (),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonCorrectedSelection : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Other",
                    folders = new CategoryEvidence(complete = false, entries = ()),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = true,
            hasFailure = false,
            why = (),
            selection = (),
            categories = (),
            correctUse = true,
            folders = ("src", "tests"),
            modules = ("Core"),
            internalParts = ("Worker"),
            interfaces = (),
            dependencies = ("Base")));

    item comparisonAmbiguous : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("multiple matching components"),
            selection = ("Core"),
            categories = (),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonCorrectedModel : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Other",
                    folders = new CategoryEvidence(complete = false, entries = ()),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))),
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = true,
            hasFailure = false,
            why = (),
            selection = (),
            categories = (),
            correctUse = true,
            folders = ("src", "tests"),
            modules = ("Core"),
            internalParts = ("Worker"),
            interfaces = (),
            dependencies = ("Base")));

    item comparisonMissingFolders : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = false, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("folders"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonMissingModules : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = false, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("modules"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonMissingParts : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = false, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("internal parts"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonMissingInterfaces : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = false, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("interfaces"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonMissingDependencies : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = true, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = false, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("dependencies"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonCombinedGaps : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = false, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = true, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = false, entries = ())))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("folders", "dependencies"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item comparisonNewGap : VerificationExample = new VerificationExample(
        modelInput = new SubmittedModel(
            readable = true,
            components = (
                new ComponentEvidence(
                    selectionKey = "Core",
                    folders = new CategoryEvidence(complete = false, entries = ("src", "tests")),
                    modules = new CategoryEvidence(complete = false, entries = ("Core")),
                    internalParts = new CategoryEvidence(complete = true, entries = ("Worker")),
                    interfaces = new CategoryEvidence(complete = true, entries = ()),
                    dependencies = new CategoryEvidence(complete = true, entries = ("Base"))))),
        selectionKey = "Core",
        intendedUse = StructureUse::comparison,
        expected = new ReplyObservation(
            hasStructure = false,
            hasFailure = true,
            why = ("unresolved categories"),
            selection = (),
            categories = ("folders", "modules"),
            correctUse = false,
            folders = (),
            modules = (),
            internalParts = (),
            interfaces = (),
            dependencies = ()));

    item setupSelectionRetry : RetryExample = new RetryExample(initial = setupUnmatched, corrected = setupCorrectedSelection);

    item setupModelRetry : RetryExample = new RetryExample(initial = setupAmbiguous, corrected = setupCorrectedModel);

    item setupGapRetry : RetryExample = new RetryExample(initial = setupCombinedGaps, corrected = setupNewGap);

    item comparisonSelectionRetry : RetryExample = new RetryExample(initial = comparisonUnmatched, corrected = comparisonCorrectedSelection);

    item comparisonModelRetry : RetryExample = new RetryExample(initial = comparisonAmbiguous, corrected = comparisonCorrectedModel);

    item comparisonGapRetry : RetryExample = new RetryExample(initial = comparisonCombinedGaps, corrected = comparisonNewGap);
}
