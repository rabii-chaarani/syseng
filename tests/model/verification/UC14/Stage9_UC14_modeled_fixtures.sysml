package Stage9UC14Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC14Workflow::*;
    private import SysengUC14Examination::*;
    private import SysengUC14Validation::*;
    private import SysengUC14VerificationExamples::*;

    part system : Syseng;

    item inaccessibleRevision : VerificationExample = new VerificationExample(
        examination = new Examination(
            snapshotId = "v1",
            scope = "api",
            accessible = false,
            clearScope = true,
            citedEvidence = ("v1:api/src:1 implements api in v1"),
            gaps = ()),
        submissions = (),
        expected = new ReplyObservation(
            hasEvidence = false,
            revision = (),
            scopeName = (),
            citations = (),
            gaps = (),
            reasons = ("Requested snapshot inaccessible. Supply access to the requested snapshot."),
            receiptCount = 0,
            drafts = (),
            statuses = (),
            findings = (),
            blockers = ()));

    item ambiguousScope : VerificationExample = new VerificationExample(
        examination = new Examination(
            snapshotId = "v2",
            scope = "api",
            accessible = true,
            clearScope = false,
            citedEvidence = ("v2:api/src:1 implements api in v2"),
            gaps = ()),
        submissions = (),
        expected = new ReplyObservation(
            hasEvidence = false,
            revision = (),
            scopeName = (),
            citations = (),
            gaps = (),
            reasons = ("Ambiguous scope. Identify the intended code elements."),
            receiptCount = 0,
            drafts = (),
            statuses = (),
            findings = (),
            blockers = ()));

    item firstRevision : VerificationExample = new VerificationExample(
        examination = new Examination(
            snapshotId = "v2",
            scope = "api",
            accessible = true,
            clearScope = true,
            citedEvidence = ("v2:api/src:1 implements api in v2"),
            gaps = ()),
        submissions = (
            new Submission(
                contents = "package Shared { /* model v1 */ }",
                allChecksSucceeded = false,
                violationEstablished = true,
                findings = ("bad binding"),
                blocker = ())),
        expected = new ReplyObservation(
            hasEvidence = true,
            revision = ("v2"),
            scopeName = ("api"),
            citations = ("v2:api/src:1 implements api in v2"),
            gaps = (),
            reasons = (),
            receiptCount = 1,
            drafts = ("package Shared { /* model v1 */ }"),
            statuses = ("failed"),
            findings = ("bad binding"),
            blockers = ()));

    item partialEvidence : VerificationExample = new VerificationExample(
        examination = new Examination(
            snapshotId = "v1",
            scope = "api",
            accessible = true,
            clearScope = true,
            citedEvidence = ("v1:api/src:1 implements api in v1"),
            gaps = ("policy requires runtime config")),
        submissions = (
            new Submission(
                contents = "package Shared { /* model v1 */ }",
                allChecksSucceeded = false,
                violationEstablished = true,
                findings = ("bad binding"),
                blocker = ()),
            new Submission(
                contents = "package Shared { /* model v2 */ }",
                allChecksSucceeded = true,
                violationEstablished = false,
                findings = (),
                blocker = ()),
            new Submission(
                contents = "package Shared { /* model v3 */ }",
                allChecksSucceeded = true,
                violationEstablished = false,
                findings = (),
                blocker = ()),
            new Submission(
                contents = "package Shared { /* model v4 */ }",
                allChecksSucceeded = false,
                violationEstablished = false,
                findings = ("prior finding"),
                blocker = "check interrupted")),
        expected = new ReplyObservation(
            hasEvidence = true,
            revision = ("v1"),
            scopeName = ("api"),
            citations = ("v1:api/src:1 implements api in v1"),
            gaps = ("policy requires runtime config"),
            reasons = (),
            receiptCount = 4,
            drafts = (
                "package Shared { /* model v1 */ }",
                "package Shared { /* model v2 */ }",
                "package Shared { /* model v3 */ }",
                "package Shared { /* model v4 */ }"),
            statuses = ("failed", "passed", "passed", "incomplete"),
            findings = ("bad binding", "prior finding"),
            blockers = ("check interrupted")));

    item alternateScope : VerificationExample = new VerificationExample(
        examination = new Examination(
            snapshotId = "v1",
            scope = "cli",
            accessible = true,
            clearScope = true,
            citedEvidence = ("v1:cli/src:1 implements cli in v1"),
            gaps = ()),
        submissions = (
            new Submission(
                contents = "package Shared { /* model v2 */ }",
                allChecksSucceeded = true,
                violationEstablished = false,
                findings = (),
                blocker = ())),
        expected = new ReplyObservation(
            hasEvidence = true,
            revision = ("v1"),
            scopeName = ("cli"),
            citations = ("v1:cli/src:1 implements cli in v1"),
            gaps = (),
            reasons = (),
            receiptCount = 1,
            drafts = ("package Shared { /* model v2 */ }"),
            statuses = ("passed"),
            findings = (),
            blockers = ()));

    item secondRevision : VerificationExample = new VerificationExample(
        examination = new Examination(
            snapshotId = "v1",
            scope = "api",
            accessible = true,
            clearScope = true,
            citedEvidence = ("v1:api/src:1 implements api in v1"),
            gaps = ()),
        submissions = (),
        expected = new ReplyObservation(
            hasEvidence = true,
            revision = ("v1"),
            scopeName = ("api"),
            citations = ("v1:api/src:1 implements api in v1"),
            gaps = (),
            reasons = (),
            receiptCount = 0,
            drafts = (),
            statuses = (),
            findings = (),
            blockers = ()));

    item bothBlockers : VerificationExample = new VerificationExample(
        examination = new Examination(
            snapshotId = "v1",
            scope = "api",
            accessible = false,
            clearScope = false,
            citedEvidence = ("v1:api/src:1 implements api in v1"),
            gaps = ()),
        submissions = (),
        expected = new ReplyObservation(
            hasEvidence = false,
            revision = (),
            scopeName = (),
            citations = (),
            gaps = (),
            reasons = (
                "Requested snapshot inaccessible. Supply access to the requested snapshot.",
                "Ambiguous scope. Identify the intended code elements."),
            receiptCount = 0,
            drafts = (),
            statuses = (),
            findings = (),
            blockers = ()));
}
