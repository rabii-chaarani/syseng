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
out attribute draft1 : Boolean;
out attribute status1 : Boolean;
out attribute findings1 : Boolean;
out attribute finding1_0 : Boolean;
out attribute blocker1 : Boolean;
out attribute draft2 : Boolean;
out attribute status2 : Boolean;
out attribute findings2 : Boolean;
out attribute blocker2 : Boolean;
out attribute draft3 : Boolean;
out attribute status3 : Boolean;
out attribute findings3 : Boolean;
out attribute blocker3 : Boolean;
out attribute draft4 : Boolean;
out attribute status4 : Boolean;
out attribute findings4 : Boolean;
out attribute blocker4 : Boolean;
out attribute draft5 : Boolean;
out attribute status5 : Boolean;
out attribute findings5 : Boolean;
out attribute finding5_0 : Boolean;
out attribute blocker5 : Boolean;
first start;
then send new ModellingInvocation(examination = new Examination(snapshotId = "rev-B", scope = "api", accessible = true, clearScope = true, citedEvidence = ("rev-B:api/service:8"), gaps = ("missing config")), submissions = (new Submission(contents = "package Shared { /* original */ }", allChecksSucceeded = false, violationEstablished = true, findings = ("violation"), blocker = ()), new Submission(contents = "package Shared { /* fixed */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* fixed */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* also fixed */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* partial */ }", allChecksSucceeded = false, violationEstablished = false, findings = ("prior finding"), blocker = "interrupted"))) to receiver;
then send new ModellingInvocation(examination = new Examination(snapshotId = "rev-B", scope = "api", accessible = true, clearScope = true, citedEvidence = ("rev-B:api/service:8"), gaps = ("missing config")), submissions = (new Submission(contents = "package Shared { /* original */ }", allChecksSucceeded = false, violationEstablished = true, findings = ("violation"), blocker = ()), new Submission(contents = "package Shared { /* fixed */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* fixed */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* also fixed */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* partial */ }", allChecksSucceeded = false, violationEstablished = false, findings = ("prior finding"), blocker = "interrupted"))) to receiver;
then accept after 1 [SI::s];
then action inspect {
assign finished := receiver.life.result->notEmpty();
assign replyCount := receiver.life.result.presentations->size() == 5;
assign version := receiver.life.result.evidence.snapshotId == "rev-B";
assign scope := receiver.life.result.evidence.scope == "api";
assign citations := receiver.life.result.evidence.citedEvidence == "rev-B:api/service:8";
assign noBlock := receiver.life.result.clarification->isEmpty();
assign gapCount := receiver.life.result.evidence.gaps->size() == 1;
assign gap0 := receiver.life.result.evidence.gaps->includes("missing config");
assign draft1 := receiver.life.result.presentations#(1).contents == "package Shared { /* original */ }";
assign status1 := receiver.life.result.presentations#(1).status == "failed";
assign findings1 := receiver.life.result.presentations#(1).findings->size() == 1;
assign finding1_0 := receiver.life.result.presentations#(1).findings->includes("violation");
assign blocker1 := receiver.life.result.presentations#(1).blocker->isEmpty();
assign draft2 := receiver.life.result.presentations#(2).contents == "package Shared { /* fixed */ }";
assign status2 := receiver.life.result.presentations#(2).status == "passed";
assign findings2 := receiver.life.result.presentations#(2).findings->size() == 0;
assign blocker2 := receiver.life.result.presentations#(2).blocker->isEmpty();
assign draft3 := receiver.life.result.presentations#(3).contents == "package Shared { /* fixed */ }";
assign status3 := receiver.life.result.presentations#(3).status == "passed";
assign findings3 := receiver.life.result.presentations#(3).findings->size() == 0;
assign blocker3 := receiver.life.result.presentations#(3).blocker->isEmpty();
assign draft4 := receiver.life.result.presentations#(4).contents == "package Shared { /* also fixed */ }";
assign status4 := receiver.life.result.presentations#(4).status == "passed";
assign findings4 := receiver.life.result.presentations#(4).findings->size() == 0;
assign blocker4 := receiver.life.result.presentations#(4).blocker->isEmpty();
assign draft5 := receiver.life.result.presentations#(5).contents == "package Shared { /* partial */ }";
assign status5 := receiver.life.result.presentations#(5).status == "incomplete";
assign findings5 := receiver.life.result.presentations#(5).findings->size() == 1;
assign finding5_0 := receiver.life.result.presentations#(5).findings->includes("prior finding");
assign blocker5 := receiver.life.result.presentations#(5).blocker == "interrupted";
}
then done;
}
}