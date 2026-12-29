package UC14Trace {
        private import ScalarValues::*;
        private import SequenceFunctions::*;
        private import SysengUC14Workflow::*;
        private import SysengUC14Examination::*;
        private import SysengUC14Validation::*;
        action exercise {
    out attribute receipt0 : Boolean;
out attribute evidence0 : Boolean;
out attribute reasonCount0 : Boolean;
out attribute reason00 : Boolean;
out attribute receipt1 : Boolean;
out attribute evidence1 : Boolean;
out attribute reasonCount1 : Boolean;
out attribute reason01 : Boolean;
out attribute receipt2 : Boolean;
out attribute evidence2 : Boolean;
out attribute source2 : Boolean;
out attribute gapCount2 : Boolean;
out attribute draft12 : Boolean;
out attribute verdict12 : Boolean;
out attribute receipt3 : Boolean;
out attribute evidence3 : Boolean;
out attribute source3 : Boolean;
out attribute gapCount3 : Boolean;
out attribute draft13 : Boolean;
out attribute verdict13 : Boolean;
out attribute draft23 : Boolean;
out attribute verdict23 : Boolean;
out attribute draft33 : Boolean;
out attribute verdict33 : Boolean;
out attribute draft43 : Boolean;
out attribute verdict43 : Boolean;
out attribute blocker3 : Boolean;
out attribute finding3 : Boolean;
out attribute receipt4 : Boolean;
out attribute evidence4 : Boolean;
out attribute source4 : Boolean;
out attribute gapCount4 : Boolean;
out attribute draft14 : Boolean;
out attribute verdict14 : Boolean;
out attribute receipt5 : Boolean;
out attribute evidence5 : Boolean;
out attribute source5 : Boolean;
out attribute gapCount5 : Boolean;
out attribute receipt6 : Boolean;
out attribute evidence6 : Boolean;
out attribute reasonCount6 : Boolean;
out attribute reason06 : Boolean;
out attribute reason16 : Boolean;
first start;
then action call0 : ModelExistingCodebaseWorkflow { in item :>> examination = new Examination(snapshotId = "v1", scope = "api", accessible = false, clearScope = true, citedEvidence = ("v1:api/src:1 implements api in v1"), gaps = ()); in item :>> submissions = (); }
then action inspect0 { assign receipt0 := call0.presentations->size() == 0; assign evidence0 := call0.evidence->notEmpty(); assign reasonCount0 := call0.clarification->size() == 1; assign reason00 := call0.clarification->includes("Requested snapshot inaccessible. Supply access to the requested snapshot."); }
then action call1 : ModelExistingCodebaseWorkflow { in item :>> examination = new Examination(snapshotId = "v2", scope = "api", accessible = true, clearScope = false, citedEvidence = ("v2:api/src:1 implements api in v2"), gaps = ()); in item :>> submissions = (); }
then action inspect1 { assign receipt1 := call1.presentations->size() == 0; assign evidence1 := call1.evidence->notEmpty(); assign reasonCount1 := call1.clarification->size() == 1; assign reason01 := call1.clarification->includes("Ambiguous scope. Identify the intended code elements."); }
then action call2 : ModelExistingCodebaseWorkflow { in item :>> examination = new Examination(snapshotId = "v2", scope = "api", accessible = true, clearScope = true, citedEvidence = ("v2:api/src:1 implements api in v2"), gaps = ()); in item :>> submissions = (new Submission(contents = "package Shared { /* model v1 */ }", allChecksSucceeded = false, violationEstablished = true, findings = ("bad binding"), blocker = ())); }
then action inspect2 { assign receipt2 := call2.presentations->size() == 1; assign evidence2 := call2.evidence->notEmpty(); assign source2 := call2.evidence.citedEvidence == "v2:api/src:1 implements api in v2"; assign gapCount2 := call2.evidence.gaps->size() == 0; assign draft12 := call2.presentations#(1).contents == "package Shared { /* model v1 */ }"; assign verdict12 := call2.presentations#(1).status == "failed"; }
then action call3 : ModelExistingCodebaseWorkflow { in item :>> examination = new Examination(snapshotId = "v1", scope = "api", accessible = true, clearScope = true, citedEvidence = ("v1:api/src:1 implements api in v1"), gaps = ("policy requires runtime config")); in item :>> submissions = (new Submission(contents = "package Shared { /* model v1 */ }", allChecksSucceeded = false, violationEstablished = true, findings = ("bad binding"), blocker = ()), new Submission(contents = "package Shared { /* model v2 */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* model v3 */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ()), new Submission(contents = "package Shared { /* model v4 */ }", allChecksSucceeded = false, violationEstablished = false, findings = ("prior finding"), blocker = "check interrupted")); }
then action inspect3 { assign receipt3 := call3.presentations->size() == 4; assign evidence3 := call3.evidence->notEmpty(); assign source3 := call3.evidence.citedEvidence == "v1:api/src:1 implements api in v1"; assign gapCount3 := call3.evidence.gaps->size() == 1; assign draft13 := call3.presentations#(1).contents == "package Shared { /* model v1 */ }"; assign verdict13 := call3.presentations#(1).status == "failed"; assign draft23 := call3.presentations#(2).contents == "package Shared { /* model v2 */ }"; assign verdict23 := call3.presentations#(2).status == "passed"; assign draft33 := call3.presentations#(3).contents == "package Shared { /* model v3 */ }"; assign verdict33 := call3.presentations#(3).status == "passed"; assign draft43 := call3.presentations#(4).contents == "package Shared { /* model v4 */ }"; assign verdict43 := call3.presentations#(4).status == "incomplete"; assign blocker3 := call3.presentations#(4).blocker == "check interrupted"; assign finding3 := call3.presentations#(4).findings == "prior finding"; }
then action call4 : ModelExistingCodebaseWorkflow { in item :>> examination = new Examination(snapshotId = "v1", scope = "cli", accessible = true, clearScope = true, citedEvidence = ("v1:cli/src:1 implements cli in v1"), gaps = ()); in item :>> submissions = (new Submission(contents = "package Shared { /* model v2 */ }", allChecksSucceeded = true, violationEstablished = false, findings = (), blocker = ())); }
then action inspect4 { assign receipt4 := call4.presentations->size() == 1; assign evidence4 := call4.evidence->notEmpty(); assign source4 := call4.evidence.citedEvidence == "v1:cli/src:1 implements cli in v1"; assign gapCount4 := call4.evidence.gaps->size() == 0; assign draft14 := call4.presentations#(1).contents == "package Shared { /* model v2 */ }"; assign verdict14 := call4.presentations#(1).status == "passed"; }
then action call5 : ModelExistingCodebaseWorkflow { in item :>> examination = new Examination(snapshotId = "v1", scope = "api", accessible = true, clearScope = true, citedEvidence = ("v1:api/src:1 implements api in v1"), gaps = ()); in item :>> submissions = (); }
then action inspect5 { assign receipt5 := call5.presentations->size() == 0; assign evidence5 := call5.evidence->notEmpty(); assign source5 := call5.evidence.citedEvidence == "v1:api/src:1 implements api in v1"; assign gapCount5 := call5.evidence.gaps->size() == 0; }
then action call6 : ModelExistingCodebaseWorkflow { in item :>> examination = new Examination(snapshotId = "v1", scope = "api", accessible = false, clearScope = false, citedEvidence = ("v1:api/src:1 implements api in v1"), gaps = ()); in item :>> submissions = (); }
then action inspect6 { assign receipt6 := call6.presentations->size() == 0; assign evidence6 := call6.evidence->notEmpty(); assign reasonCount6 := call6.clarification->size() == 2; assign reason06 := call6.clarification->includes("Requested snapshot inaccessible. Supply access to the requested snapshot."); assign reason16 := call6.clarification->includes("Ambiguous scope. Identify the intended code elements."); }
then done;
}
}