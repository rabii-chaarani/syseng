package Fixture {
private import SysengUC04Lifecycle::*;
private import SysengUC04Workflow::*;
private import ScalarValues::*;
private import SequenceFunctions::*;
private import ControlFunctions::*;
part original { exhibit state life : UC04InvocationLifecycle { ref item :>> submission = new ScaffoldSubmission(readDiagnostic = (), layoutDiagnostic = (), components = (new ModelledComponent(componentName = "Core", owningComponents = ()), new ModelledComponent(componentName = "Worker", owningComponents = ("Core")))); } }
part empty { exhibit state life : UC04InvocationLifecycle { ref item :>> submission = new ScaffoldSubmission(readDiagnostic = (), layoutDiagnostic = (), components = ()); } }
part unreadable { exhibit state life : UC04InvocationLifecycle { ref item :>> submission = new ScaffoldSubmission(readDiagnostic = ("read failed"), layoutDiagnostic = (), components = (new ModelledComponent(componentName = "Core", owningComponents = ()), new ModelledComponent(componentName = "Worker", owningComponents = ("Core")))); } }
part layout { exhibit state life : UC04InvocationLifecycle { ref item :>> submission = new ScaffoldSubmission(readDiagnostic = (), layoutDiagnostic = ("ambiguous owner"), components = (new ModelledComponent(componentName = "Core", owningComponents = ()), new ModelledComponent(componentName = "Worker", owningComponents = ("Core")))); } }
part both { exhibit state life : UC04InvocationLifecycle { ref item :>> submission = new ScaffoldSubmission(readDiagnostic = ("read failed"), layoutDiagnostic = ("ambiguous owner"), components = (new ModelledComponent(componentName = "Core", owningComponents = ()), new ModelledComponent(componentName = "Worker", owningComponents = ("Core")))); } }
part corrected { exhibit state life : UC04InvocationLifecycle { ref item :>> submission = new ScaffoldSubmission(readDiagnostic = (), layoutDiagnostic = (), components = (new ModelledComponent(componentName = "Service", owningComponents = ()), new ModelledComponent(componentName = "Worker", owningComponents = ("Service")))); } }
action inspect {
out attribute original_present : Boolean;
out attribute original_reason : String[0..1];
out attribute original_directories : Integer;
out attribute original_path0 : Boolean;
out attribute original_path1 : Boolean;
out attribute empty_present : Boolean;
out attribute empty_reason : String[0..1];
out attribute empty_directories : Integer;
out attribute unreadable_present : Boolean;
out attribute unreadable_reason : String[0..1];
out attribute unreadable_directories : Integer;
out attribute layout_present : Boolean;
out attribute layout_reason : String[0..1];
out attribute layout_directories : Integer;
out attribute both_present : Boolean;
out attribute both_reason : String[0..1];
out attribute both_directories : Integer;
out attribute corrected_present : Boolean;
out attribute corrected_reason : String[0..1];
out attribute corrected_directories : Integer;
out attribute corrected_path0 : Boolean;
out attribute corrected_path1 : Boolean;
first start; then action observe {
assign original_present := original.life.scaffold->notEmpty();
assign original_reason := original.life.blocker;
assign original_directories := original.life.scaffold.directories->size();
assign original_path0 := original.life.scaffold.directories->exists { in d : DirectoryPlacement; d.segments == ("Core") };
assign original_path1 := original.life.scaffold.directories->exists { in d : DirectoryPlacement; d.segments == ("Core", "Worker") };
assign empty_present := empty.life.scaffold->notEmpty();
assign empty_reason := empty.life.blocker;
assign empty_directories := empty.life.scaffold.directories->size();
assign unreadable_present := unreadable.life.scaffold->notEmpty();
assign unreadable_reason := unreadable.life.blocker;
assign unreadable_directories := unreadable.life.scaffold.directories->size();
assign layout_present := layout.life.scaffold->notEmpty();
assign layout_reason := layout.life.blocker;
assign layout_directories := layout.life.scaffold.directories->size();
assign both_present := both.life.scaffold->notEmpty();
assign both_reason := both.life.blocker;
assign both_directories := both.life.scaffold.directories->size();
assign corrected_present := corrected.life.scaffold->notEmpty();
assign corrected_reason := corrected.life.blocker;
assign corrected_directories := corrected.life.scaffold.directories->size();
assign corrected_path0 := corrected.life.scaffold.directories->exists { in d : DirectoryPlacement; d.segments == ("Service") };
assign corrected_path1 := corrected.life.scaffold.directories->exists { in d : DirectoryPlacement; d.segments == ("Service", "Worker") };
} then done; } }