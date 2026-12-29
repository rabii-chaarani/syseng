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
out attribute withheld : Boolean;
out attribute causeCount : Boolean;
out attribute cause0 : Boolean;
out attribute cause1 : Boolean;
first start;
then send new ModellingInvocation(examination = new Examination(snapshotId = "rev-B", scope = "api", accessible = false, clearScope = false, citedEvidence = ("rev-B:api/service:8"), gaps = ()), submissions = ()) to receiver;
then send new ModellingInvocation(examination = new Examination(snapshotId = "rev-B", scope = "api", accessible = false, clearScope = false, citedEvidence = ("rev-B:api/service:8"), gaps = ()), submissions = ()) to receiver;
then accept after 1 [SI::s];
then action inspect {
assign finished := receiver.life.result->notEmpty();
assign replyCount := receiver.life.result.presentations->size() == 0;
assign withheld := receiver.life.result.evidence->isEmpty();
assign causeCount := receiver.life.result.clarification->size() == 2;
assign cause0 := receiver.life.result.clarification->includes("Requested snapshot inaccessible. Supply access to the requested snapshot.");
assign cause1 := receiver.life.result.clarification->includes("Ambiguous scope. Identify the intended code elements.");
}
then done;
}
}