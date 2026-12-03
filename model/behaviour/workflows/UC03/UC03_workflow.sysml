package SysengUC03Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC03Admission::IdentifyComponent;
    private import SysengUC03Assessment::AssessComponent;
    private import SysengUC03Structure::*;
    private import SysengUC03::GenerateComponentStructure;
    private import SysengSystem::Syseng;

    action def GenerateComponentStructureWorkflow {
        doc /* One agent request reads the submitted model and returns either
               structure or a failure report. A retry starts a new invocation. */
        in item modelInput : SubmittedModel;
        in attribute selectionKey : String;
        in attribute intendedUse : StructureUse;
        out item structure : ComponentStructure[0..1];
        out item failure : GenerationFailure[0..1];

        first start;
        then action identify : IdentifyComponent {
            in item :>> submittedModel = modelInput;
            in attribute :>> selection = selectionKey;
        }
        then admissionRoute;
        decide admissionRoute;
        if identify.component->notEmpty() then assessCategories;
        else returnFailure;
        action returnFailure { assign failure := identify.failure; }
        then done;

        action assessCategories : AssessComponent {
            in item :>> component = identify.component;
            in attribute :>> purpose = intendedUse;
        }
        then action reply {
            assign structure := assessCategories.structure;
            assign failure := assessCategories.failure;
        }
        then done;
    }

    part syseng : Syseng { perform action generate : GenerateComponentStructureWorkflow; }
    dependency useCaseTrace from GenerateComponentStructureWorkflow to GenerateComponentStructure;
}
