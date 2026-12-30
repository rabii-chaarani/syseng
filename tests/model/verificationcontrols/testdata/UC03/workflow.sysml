package UC03Trace {
        private import ScalarValues::*;
        private import SequenceFunctions::*;
        private import SysengUC03Workflow::*;
        private import SysengUC03Structure::*;
        action exercise {
    out attribute hasStructure0 : Boolean;
out attribute hasFailure0 : Boolean;
out attribute why0 : String;
out attribute selection0 : String[*];
out attribute categories0 : String[*];
out attribute hasStructure1 : Boolean;
out attribute hasFailure1 : Boolean;
out attribute why1 : String;
out attribute selection1 : String[*];
out attribute categories1 : String[*];
out attribute hasStructure2 : Boolean;
out attribute hasFailure2 : Boolean;
out attribute correctUse2 : Boolean;
out attribute folders2 : String[*];
out attribute modules2 : String[*];
out attribute internalParts2 : String[*];
out attribute interfaces2 : String[*];
out attribute dependencies2 : String[*];
out attribute hasStructure3 : Boolean;
out attribute hasFailure3 : Boolean;
out attribute why3 : String;
out attribute selection3 : String[*];
out attribute categories3 : String[*];
out attribute hasStructure4 : Boolean;
out attribute hasFailure4 : Boolean;
out attribute correctUse4 : Boolean;
out attribute folders4 : String[*];
out attribute modules4 : String[*];
out attribute internalParts4 : String[*];
out attribute interfaces4 : String[*];
out attribute dependencies4 : String[*];
out attribute hasStructure5 : Boolean;
out attribute hasFailure5 : Boolean;
out attribute why5 : String;
out attribute selection5 : String[*];
out attribute categories5 : String[*];
out attribute hasStructure6 : Boolean;
out attribute hasFailure6 : Boolean;
out attribute why6 : String;
out attribute selection6 : String[*];
out attribute categories6 : String[*];
out attribute hasStructure7 : Boolean;
out attribute hasFailure7 : Boolean;
out attribute why7 : String;
out attribute selection7 : String[*];
out attribute categories7 : String[*];
out attribute hasStructure8 : Boolean;
out attribute hasFailure8 : Boolean;
out attribute why8 : String;
out attribute selection8 : String[*];
out attribute categories8 : String[*];
out attribute hasStructure9 : Boolean;
out attribute hasFailure9 : Boolean;
out attribute why9 : String;
out attribute selection9 : String[*];
out attribute categories9 : String[*];
out attribute hasStructure10 : Boolean;
out attribute hasFailure10 : Boolean;
out attribute why10 : String;
out attribute selection10 : String[*];
out attribute categories10 : String[*];
out attribute hasStructure11 : Boolean;
out attribute hasFailure11 : Boolean;
out attribute why11 : String;
out attribute selection11 : String[*];
out attribute categories11 : String[*];
first start;
then action call0 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = false, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect0 { assign hasStructure0 := call0.structure->notEmpty(); assign hasFailure0 := call0.failure->notEmpty(); assign why0 := call0.failure.reason; assign selection0 := call0.failure.unresolvedSelection; assign categories0 := call0.failure.unresolvedCategories; }
then action call1 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Other", folders = new CategoryEvidence(complete = false, entries = ()), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base"))), new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Unknown";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect1 { assign hasStructure1 := call1.structure->notEmpty(); assign hasFailure1 := call1.failure->notEmpty(); assign why1 := call1.failure.reason; assign selection1 := call1.failure.unresolvedSelection; assign categories1 := call1.failure.unresolvedCategories; }
then action call2 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Other", folders = new CategoryEvidence(complete = false, entries = ()), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base"))), new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect2 { assign hasStructure2 := call2.structure->notEmpty(); assign hasFailure2 := call2.failure->notEmpty(); assign correctUse2 := call2.structure.intendedUse == StructureUse::MODE; assign folders2 := call2.structure.folders; assign modules2 := call2.structure.modules; assign internalParts2 := call2.structure.internalParts; assign interfaces2 := call2.structure.interfaces; assign dependencies2 := call2.structure.dependencies; }
then action call3 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base"))), new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect3 { assign hasStructure3 := call3.structure->notEmpty(); assign hasFailure3 := call3.failure->notEmpty(); assign why3 := call3.failure.reason; assign selection3 := call3.failure.unresolvedSelection; assign categories3 := call3.failure.unresolvedCategories; }
then action call4 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Other", folders = new CategoryEvidence(complete = false, entries = ()), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base"))), new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect4 { assign hasStructure4 := call4.structure->notEmpty(); assign hasFailure4 := call4.failure->notEmpty(); assign correctUse4 := call4.structure.intendedUse == StructureUse::MODE; assign folders4 := call4.structure.folders; assign modules4 := call4.structure.modules; assign internalParts4 := call4.structure.internalParts; assign interfaces4 := call4.structure.interfaces; assign dependencies4 := call4.structure.dependencies; }
then action call5 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = false, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect5 { assign hasStructure5 := call5.structure->notEmpty(); assign hasFailure5 := call5.failure->notEmpty(); assign why5 := call5.failure.reason; assign selection5 := call5.failure.unresolvedSelection; assign categories5 := call5.failure.unresolvedCategories; }
then action call6 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = false, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect6 { assign hasStructure6 := call6.structure->notEmpty(); assign hasFailure6 := call6.failure->notEmpty(); assign why6 := call6.failure.reason; assign selection6 := call6.failure.unresolvedSelection; assign categories6 := call6.failure.unresolvedCategories; }
then action call7 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = false, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect7 { assign hasStructure7 := call7.structure->notEmpty(); assign hasFailure7 := call7.failure->notEmpty(); assign why7 := call7.failure.reason; assign selection7 := call7.failure.unresolvedSelection; assign categories7 := call7.failure.unresolvedCategories; }
then action call8 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = false, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect8 { assign hasStructure8 := call8.structure->notEmpty(); assign hasFailure8 := call8.failure->notEmpty(); assign why8 := call8.failure.reason; assign selection8 := call8.failure.unresolvedSelection; assign categories8 := call8.failure.unresolvedCategories; }
then action call9 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = true, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = false, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect9 { assign hasStructure9 := call9.structure->notEmpty(); assign hasFailure9 := call9.failure->notEmpty(); assign why9 := call9.failure.reason; assign selection9 := call9.failure.unresolvedSelection; assign categories9 := call9.failure.unresolvedCategories; }
then action call10 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = false, entries = ("src", "tests")), modules = new CategoryEvidence(complete = true, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = false, entries = ()))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect10 { assign hasStructure10 := call10.structure->notEmpty(); assign hasFailure10 := call10.failure->notEmpty(); assign why10 := call10.failure.reason; assign selection10 := call10.failure.unresolvedSelection; assign categories10 := call10.failure.unresolvedCategories; }
then action call11 : GenerateComponentStructureWorkflow {
            in item :>> modelInput = new SubmittedModel(readable = true, components = (new ComponentEvidence(selectionKey = "Core", folders = new CategoryEvidence(complete = false, entries = ("src", "tests")), modules = new CategoryEvidence(complete = false, entries = ("Core")), internalParts = new CategoryEvidence(complete = true, entries = ("Worker")), interfaces = new CategoryEvidence(complete = true, entries = ()), dependencies = new CategoryEvidence(complete = true, entries = ("Base")))));
            in attribute :>> selectionKey = "Core";
            in attribute :>> intendedUse = StructureUse::MODE;
        }
then action inspect11 { assign hasStructure11 := call11.structure->notEmpty(); assign hasFailure11 := call11.failure->notEmpty(); assign why11 := call11.failure.reason; assign selection11 := call11.failure.unresolvedSelection; assign categories11 := call11.failure.unresolvedCategories; }
then done;
}
}