package SysengUC05Workflow {
    private import SysengUC05Evidence::*;
    private import SysengUC05Generation::*;
    private import SysengSystem::Syseng;
    private import SysengUC05::GenerateSourceCode;
    private import SysengWorkflowContracts::SourceFile;

    action def GenerateSourceCodeWorkflow {
        doc /* Evaluate one submitted model and target. A corrected submission
               starts a fresh invocation. The separate emission observation
               provides the exact files from this invocation's generator. */
        in item request : SourceRequest;
        in item emission : SourceEmission[0..1];
        out item reply : GenerationReply[0..1];
        out item files : SourceFile[*] ordered;
        out attribute executionFault : ScalarValues::String[0..1];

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
            in item :>> emission = GenerateSourceCodeWorkflow::emission;
        }
        then action returnResult {
            assign reply := generate.reply;
            assign files := generate.files;
            assign executionFault := generate.executionFault;
        }
        then done;
    }

    part syseng : Syseng { perform action generate : GenerateSourceCodeWorkflow; }
    dependency useCaseTrace from GenerateSourceCodeWorkflow to GenerateSourceCode;
}
