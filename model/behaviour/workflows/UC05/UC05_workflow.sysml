package SysengUC05Workflow {
    private import SysengUC05Evidence::*;
    private import SysengUC05Generation::*;
    private import SysengSystem::Syseng;
    private import SysengUC05::GenerateSourceCode;

    action def GenerateSourceCodeWorkflow {
        doc /* Evaluate one submitted model and target. A corrected submission
               starts a fresh invocation. File keys represent artifacts in this
               workflow; exercising the generated code belongs to verification. */
        in item request : SourceRequest;
        out item reply : GenerationReply;

        first start;
        then action checkInputs;
        then inputRoute;
        decide inputRoute;
        if request.modelReadable and request.languageUsable then generate;
        else reportInputBlockers;
        action reportInputBlockers {
            assign reply := new GenerationReply(blockers = (if request.modelReadable ? () else "unreadable model",
                if request.languageUsable ? () else "unusable target language"));
        }
        then done;

        action generate : GenerateSupportedFiles {
            in item :>> parts = request.parts;
            in attribute :>> targetLanguage = request.targetLanguage;
        }
        then action returnResult { assign reply := generate.reply; }
        then done;
    }

    part syseng : Syseng { perform action generate : GenerateSourceCodeWorkflow; }
    dependency useCaseTrace from GenerateSourceCodeWorkflow to GenerateSourceCode;
}
