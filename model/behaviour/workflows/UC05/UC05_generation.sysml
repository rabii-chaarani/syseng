package SysengUC05Generation {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC05Evidence::*;
    private import SysengUC05Emission::*;
    private import SysengWorkflowContracts::SourceFile;

    action def GenerateSupportedFiles {
        doc /* Assess support for the admitted request, then construct its reply. */
        in item parts : PartEvidence[*];
        in attribute targetLanguage : String;
        in item emission : SourceEmission[0..1];
        out item reply : GenerationReply[0..1] = new GenerationReply();
        out item files : SourceFile[*] ordered;
        out attribute executionFault : String[0..1];
        attribute supported : String[*] ordered nonunique;
        ref gaps : PartEvidence[*];

        first start;
        then assessOutputs;
        action assessOutputs {
            assign supported := parts->collect { in p : PartEvidence;
                if p.behaviourAndDependenciesSpecified ? p.fullFileKeys else p.fallbackFileKeys };
            assign gaps := parts->select { in p : PartEvidence;
                not p.behaviourAndDependenciesSpecified and p.fallbackFileKeys->isEmpty() };
            assign reply.affectedParts := gaps.partName;
            assign reply.unresolvedDependencies := gaps.missingDependencies;
        }
        then supportRoute;
        decide supportRoute;
        if supported->isEmpty() then reportZeroFiles;
        else generateFiles;
        action reportZeroFiles {
            assign reply.blockers := if parts->isEmpty() ? "empty generation scope" else "model gaps";
        }
        then done;

        action generateFiles {
            doc /* Consume the local emitter observation after path assessment. */
            assign executionFault := SourceEmissionFault(supported, emission);
        }
        then emissionRoute;
        decide emissionRoute;
        if executionFault->isEmpty() then collectFiles;
        else reportEmissionFault;
        action reportEmissionFault {
            assign reply := ();
        }
        then done;
        action collectFiles {
            assign files := emission.files;
            assign reply.returnedFiles := files.path;
            assign reply.replyLanguage := targetLanguage;
            assign reply.remainingImplementation := parts->select { in p : PartEvidence;
                not p.behaviourAndDependenciesSpecified }.fallbackFileKeys->select {
                    in path : String; files.path->includes(path) };
        }
        then gapRoute;
        decide gapRoute;
        if gaps->notEmpty() then markIncomplete;
        else deliver;
        action markIncomplete { assign reply.incomplete := true; }
        then deliver;
        action deliver;
        then done;
    }

}
