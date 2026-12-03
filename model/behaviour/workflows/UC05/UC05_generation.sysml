package SysengUC05Generation {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC05Evidence::*;

    action def GenerateSupportedFiles {
        doc /* Assess support for the admitted request, then construct its reply. */
        in item parts : PartEvidence[*];
        in attribute targetLanguage : String;
        out item reply : GenerationReply = new GenerationReply();
        attribute supported : String[*];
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
            doc /* Realise specified behaviour and emit supported interfaces and
                   stubs. Delivery requires exactly the assessed files. */
            assign reply.returnedFiles := supported;
            assign reply.replyLanguage := targetLanguage;
            assign reply.remainingImplementation := parts->select { in p : PartEvidence;
                not p.behaviourAndDependenciesSpecified }.fallbackFileKeys;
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
