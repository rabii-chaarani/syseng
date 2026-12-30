package Stage9VerdictFixture {
private import SysengSystem::Syseng;
private import SysengApprovalEvidence::*;
private import SysengUC03Verification::*;
part system : Syseng;
part finding : ValidationFinding {
    attribute :>> rule = "componentDependencyCycle";
    attribute :>> affectedElements = ("ComponentA", "ComponentB");
}
part failing : DraftValidationEvent {
    attribute :>> draftFingerprint = "original";
    attribute :>> sequence = 1;
    attribute :>> checksPassed = false;
    item :>> findings = (finding);
}
part corrected : DraftValidationEvent {
    attribute :>> draftFingerprint = "corrected";
    attribute :>> sequence = 3;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
part blocked : DraftApprovalState {
    attribute :>> draftFingerprint = "original";
    attribute :>> sequence = 2;
    attribute :>> approvalAvailable = false;
    item :>> displayedFindings = (finding);
}
part ready : DraftApprovalState {
    attribute :>> draftFingerprint = "corrected";
    attribute :>> sequence = 5;
    attribute :>> approvalAvailable = true;
}
part offered : DraftApprovalRequest {
    attribute :>> draftFingerprint = "corrected";
    attribute :>> sequence = 4;
}
}