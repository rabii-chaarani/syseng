package Stage9UC05Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC05Evidence::*;
    private import SysengUC05VerificationExecution::*;
    private import SysengUC05VerificationEvidence::MatchesSourceGenerationResult;
    private import SysengWorkflowContracts::SourceFile;
    private import ScalarValues::*;
    private import SequenceFunctions::*;

    part system : Syseng;

    item expectedCFiles : SourceFile[*] = (
        new SourceFile(path = "core.c", contents = "int ready(void) { return 1; }\n"),
        new SourceFile(path = "core.h", contents = "int ready(void);\n"),
        new SourceFile(path = "adapter.h", contents = "int adapt(void);\n"));
    item observedCFiles : SourceEmission = new SourceEmission(files = (
        new SourceFile(path = "adapter.h", contents = "int adapt(void);\n"),
        new SourceFile(path = "core.c", contents = "int ready(void) { return 1; }\n"),
        new SourceFile(path = "core.h", contents = "int ready(void);\n")));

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
        emission = observedCFiles,
        expected = new ExpectedReply(
            files = expectedCFiles,
            remainingImplementation = ("adapter.h"),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = (),
            replyLanguage = ("C"),
            incomplete = false));

    item wrongText : VerificationExample = new VerificationExample(
        request = completeWithStub.request,
        emission = new SourceEmission(files = (
            new SourceFile(path = "core.c", contents = "int ready(void) { return 0; }\n"),
            new SourceFile(path = "core.h", contents = "int ready(void);\n"),
            new SourceFile(path = "adapter.h", contents = "int adapt(void);\n"))),
        expected = completeWithStub.expected);

    item failedEmission : VerificationExample = new VerificationExample(
        request = completeWithStub.request,
        emission = new SourceEmission(files = observedCFiles.files, failure = "emitter failed"),
        expected = new ExpectedReply(executionFault = "emitter failed", incomplete = false));

    action duplicateArtifactControl {
        item duplicateFiles : SourceFile[*] = (
            new SourceFile(path = "core.c", contents = "int ready(void) { return 1; }\n"),
            new SourceFile(path = "core.c", contents = "int ready(void) { return 1; }\n"),
            new SourceFile(path = "adapter.h", contents = "int adapt(void);\n"));
        out attribute observedCount : Integer;
        out attribute accepted : Boolean;
        first start;
        then action compare {
            assign observedCount := duplicateFiles->size();
            assign accepted := MatchesSourceGenerationResult(completeWithStub.expected,
                new GenerationReply(returnedFiles = ("core.c", "core.h", "adapter.h"),
                    remainingImplementation = "adapter.h", replyLanguage = "C"),
                duplicateFiles, ());
        }
        then done;
    }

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
        emission = new SourceEmission(files = new SourceFile(path = "main.rs", contents = "fn main() {}\n")),
        expected = new ExpectedReply(
            files = new SourceFile(path = "main.rs", contents = "fn main() {}\n"),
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
        emission = observedCFiles,
        expected = new ExpectedReply(
            files = expectedCFiles,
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
            remainingImplementation = (),
            affectedParts = (),
            unresolvedDependencies = (),
            blockers = ("empty generation scope"),
            replyLanguage = (),
            incomplete = false));
}
