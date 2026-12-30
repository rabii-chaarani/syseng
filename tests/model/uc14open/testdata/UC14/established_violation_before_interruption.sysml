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
out attribute draft1 : Boolean;
out attribute status1 : Boolean;
out attribute findings1 : Boolean;
out attribute finding1_0 : Boolean;
out attribute blocker1 : Boolean;
first start;
then send new ModellingInvocation(examination = new Examination(snapshotId = "rev-B", scope = "api", accessible = true, clearScope = true, citedEvidence = ("rev-B:api/service:8"), gaps = ()), submissions = (new Submission(contents = "package Shared { /* original */ }", allChecksSucceeded = false, violationEstablished = true, findings = ("violation"), blocker = "later interruption"))) to receiver;

then accept after 1 [SI::s];
then action inspect {
assign finished := receiver.life.result->notEmpty();
assign replyCount := receiver.life.result.presentations->size() == 1;
assign version := receiver.life.result.evidence.snapshotId == "rev-B";
assign scope := receiver.life.result.evidence.scope == "api";
assign citations := receiver.life.result.evidence.citedEvidence == "rev-B:api/service:8";
assign noBlock := receiver.life.result.clarification->isEmpty();
assign gapCount := receiver.life.result.evidence.gaps->size() == 0;
assign draft1 := receiver.life.result.presentations#(1).contents == "package Shared { /* original */ }";
assign status1 := receiver.life.result.presentations#(1).status == "failed";
assign findings1 := receiver.life.result.presentations#(1).findings->size() == 1;
assign finding1_0 := receiver.life.result.presentations#(1).findings->includes("violation");
assign blocker1 := receiver.life.result.presentations#(1).blocker->isEmpty();
}
then done;
}
}