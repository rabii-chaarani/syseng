package Stage9UC05Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC05Workflow::*;
    private import SysengUC05Evidence::*;
    private import SysengUC05VerificationExecution::*;

    part system : Syseng;

    item unreadable : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = false,
            languageUsable = true,
            targetLanguage = "C",
            parts = (
                new PartEvidence(
                    partName = "Dependent",
                    behaviourAndDependenciesSpecified = false,
                    fullFileKeys = (),
                    fallbackFileKeys = (),
                    missingDependencies = ("Protocol")))),
        expected = new ExpectedReply(
            returnedFiles = (),
            remainingImplementation = (),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = ("unreadable model"),
            replyLanguage = (),
            incomplete = false));

    item completeWithStub : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = true,
            languageUsable = true,
            targetLanguage = "C",
            parts = (
                new PartEvidence(
                    partName = "Independent",
                    behaviourAndDependenciesSpecified = true,
                    fullFileKeys = ("core.c", "core.h"),
                    fallbackFileKeys = (),
                    missingDependencies = ()),
                new PartEvidence(
                    partName = "Adapter",
                    behaviourAndDependenciesSpecified = false,
                    fullFileKeys = (),
                    fallbackFileKeys = ("adapter.h"),
                    missingDependencies = ("Service")))),
        expected = new ExpectedReply(
            returnedFiles = ("core.c", "core.h", "adapter.h"),
            remainingImplementation = ("adapter.h"),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = (),
            replyLanguage = ("C"),
            incomplete = false));

    item unsupportedLanguage : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = true,
            languageUsable = false,
            targetLanguage = "unknown",
            parts = (
                new PartEvidence(
                    partName = "Independent",
                    behaviourAndDependenciesSpecified = true,
                    fullFileKeys = ("core.c", "core.h"),
                    fallbackFileKeys = (),
                    missingDependencies = ()))),
        expected = new ExpectedReply(
            returnedFiles = (),
            remainingImplementation = (),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = ("unusable target language"),
            replyLanguage = (),
            incomplete = false));

    item correctedRust : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = true,
            languageUsable = true,
            targetLanguage = "Rust",
            parts = (
                new PartEvidence(
                    partName = "Main",
                    behaviourAndDependenciesSpecified = true,
                    fullFileKeys = ("main.rs"),
                    fallbackFileKeys = (),
                    missingDependencies = ()))),
        expected = new ExpectedReply(
            returnedFiles = ("main.rs"),
            remainingImplementation = (),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = (),
            replyLanguage = ("Rust"),
            incomplete = false));

    item bothInputBlockers : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = false,
            languageUsable = false,
            targetLanguage = "C",
            parts = ()),
        expected = new ExpectedReply(
            returnedFiles = (),
            remainingImplementation = (),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = ("unreadable model", "unusable target language"),
            replyLanguage = (),
            incomplete = false));

    item mixedParts : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = true,
            languageUsable = true,
            targetLanguage = "C",
            parts = (
                new PartEvidence(
                    partName = "Dependent",
                    behaviourAndDependenciesSpecified = false,
                    fullFileKeys = (),
                    fallbackFileKeys = (),
                    missingDependencies = ("Protocol")),
                new PartEvidence(
                    partName = "Adapter",
                    behaviourAndDependenciesSpecified = false,
                    fullFileKeys = (),
                    fallbackFileKeys = ("adapter.h"),
                    missingDependencies = ("Service")),
                new PartEvidence(
                    partName = "Independent",
                    behaviourAndDependenciesSpecified = true,
                    fullFileKeys = ("core.c", "core.h"),
                    fallbackFileKeys = (),
                    missingDependencies = ()))),
        expected = new ExpectedReply(
            returnedFiles = ("core.c", "core.h", "adapter.h"),
            remainingImplementation = ("adapter.h"),
            affectedParts = ("Dependent"),
            unresolvedDependencies = ("Protocol"),
            blockers = (),
            replyLanguage = ("C"),
            incomplete = true));

    item blockedParts : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = true,
            languageUsable = true,
            targetLanguage = "C",
            parts = (
                new PartEvidence(
                    partName = "Dependent",
                    behaviourAndDependenciesSpecified = false,
                    fullFileKeys = (),
                    fallbackFileKeys = (),
                    missingDependencies = ("Protocol")))),
        expected = new ExpectedReply(
            returnedFiles = (),
            remainingImplementation = (),
            affectedParts = ("Dependent"),
            unresolvedDependencies = ("Protocol"),
            blockers = ("model gaps"),
            replyLanguage = (),
            incomplete = false));

    item emptyScope : VerificationExample = new VerificationExample(
        request = new SourceRequest(
            modelReadable = true,
            languageUsable = true,
            targetLanguage = "C",
            parts = ()),
        expected = new ExpectedReply(
            returnedFiles = (),
            remainingImplementation = (),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = ("empty generation scope"),
            replyLanguage = (),
            incomplete = false));
}
