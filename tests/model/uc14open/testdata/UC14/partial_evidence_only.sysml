package TraceUC14 {
private import ScalarValues::*;
private import SequenceFunctions::*;
private import SysengUC14Lifecycle::*;
private import SysengUC14Examination::*;
private import SysengUC14Validation::*;
part receiver { exhibit state life : UC14InvocationLifecycle; }
action exercise {
out attribute finished : Boolean;
out attribute replyCount : Boolean;
out attribute version : Boolean;
out attribute scope : Boolean;
out attribute citations : Boolean;
out attribute noBlock : Boolean;
out attribute gapCount : Boolean;
out attribute gap0 : Boolean;
first start;
then send new ModellingInvocation(examination = new Examination(snapshotId = "rev-B", scope = "api", accessible = true, clearScope = true, citedEvidence = ("rev-B:api/service:8"), gaps = ("missing config")), submissions = ()) to receiver;

then accept after 1 [SI::s];
then action inspect {
assign finished := receiver.life.result->notEmpty();
assign replyCount := receiver.life.result.presentations->size() == 0;
assign version := receiver.life.result.evidence.snapshotId == "rev-B";
assign scope := receiver.life.result.evidence.scope == "api";
assign citations := receiver.life.result.evidence.citedEvidence == "rev-B:api/service:8";
assign noBlock := receiver.life.result.clarification->isEmpty();
assign gapCount := receiver.life.result.evidence.gaps->size() == 1;
assign gap0 := receiver.life.result.evidence.gaps->includes("missing config");
}
then done;
}
}