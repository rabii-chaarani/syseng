package SysengUC05Evidence {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::SourceFile;
    item def PartEvidence {
        doc /* Evidence from one qualified part of the current model for the target.
               A file key is a supported relative output path with an established
               unique mapping across the assessed parts. The full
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

    item def SourceEmission {
        doc /* The emitter's observation for the assessed paths of this invocation. */
        item files : SourceFile[*] ordered;
        attribute failure : String[0..1];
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
