package SysengUC05VerificationEvidence {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC05Evidence::GenerationReply;
    private import SysengVerificationExecution::SameIdentifiers;
    private import SysengWorkflowContracts::SourceFile;

    item def ExpectedSourceGenerationResult {
        doc /* Independent expected files and reply fields for one modeled request. */
        item files : SourceFile[*];
        attribute executionFault : String[0..1];
        attribute remainingImplementation : String[*];
        attribute affectedParts : String[*];
        attribute unresolvedDependencies : String[*];
        attribute blockers : String[*];
        attribute replyLanguage : String[*];
        attribute incomplete : Boolean;
    }

    calc def SameSourceFiles {
        doc /* Compare the exact text associated with every returned path. */
        in item actual : SourceFile[*];
        in item expected : SourceFile[*];
        return attribute matches : Boolean = actual->size() == expected->size()
            and actual->forAll {
                in file : SourceFile;
                expected->select { in want : SourceFile;
                    file.path == want.path and file.contents == want.contents }->size() == 1 }
            and expected->forAll {
                in want : SourceFile;
                actual->select { in file : SourceFile;
                    file.path == want.path and file.contents == want.contents }->size() == 1 };
    }

    calc def MatchesSourceGenerationResult {
        doc /* Compare a captured normal reply or an observed execution fault. */
        in item expected : ExpectedSourceGenerationResult;
        in item reply : GenerationReply[0..1];
        in item files : SourceFile[*];
        in attribute executionFault : String[0..1];
        return attribute matches : Boolean =
            if expected.executionFault->notEmpty() ? reply->isEmpty() and files->isEmpty()
                and expected.files->isEmpty() and SameIdentifiers(executionFault, expected.executionFault)
            else if reply->isEmpty() ? false
            else executionFault->isEmpty()
                and SameSourceFiles(files, expected.files)
                and SameIdentifiers(reply.returnedFiles, expected.files.path)
                and SameIdentifiers(reply.remainingImplementation, expected.remainingImplementation)
                and SameIdentifiers(reply.affectedParts, expected.affectedParts)
                and SameIdentifiers(reply.unresolvedDependencies, expected.unresolvedDependencies)
                and SameIdentifiers(reply.blockers, expected.blockers)
                and SameIdentifiers(reply.replyLanguage, expected.replyLanguage)
                and reply.incomplete == expected.incomplete;
    }
}
