package SysengUC05Evidence {
    private import ScalarValues::*;
    item def PartEvidence {
        doc /* Evidence from one part of the current model for the requested language.
               A file key identifies a supported output in that language. The full
               set includes any declarations needed alongside working code.
               Fallback keys cover all declarations and stubs supported with the
               available dependency detail. An empty fallback blocks this part. */
        attribute partName : String;
        attribute behaviourAndDependenciesSpecified : Boolean;
        attribute fullFileKeys : String[*];
        attribute fallbackFileKeys : String[*];
        attribute missingDependencies : String[*];
    }

    item def SourceRequest {
        doc /* Submitted model evidence and target for this invocation. */
        attribute modelReadable : Boolean;
        attribute targetLanguage : String;
        attribute languageUsable : Boolean;
        ref parts : PartEvidence[*];
    }

    item def GenerationReply {
        doc /* Observable result of one request. */
        attribute replyLanguage : String[0..1];
        attribute returnedFiles : String[*];
        attribute remainingImplementation : String[*];
        attribute affectedParts : String[*];
        attribute unresolvedDependencies : String[*];
        attribute blockers : String[*];
        attribute incomplete : Boolean default false;
    }
}
