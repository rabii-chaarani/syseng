package SysengUC14Interface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengUC14Validation::ValidationReply;

    item def ExamineCodebase :> AgentCall {
        doc /* Identifies a repository snapshot and the requested scope.
               This invocation returns available evidence or clarification. */
        item repository : SnapshotSelection;
        attribute scope : String[0..1];
    }

    item def ExaminationReply :> WorkflowReply {
        doc /* Evidence and gaps for the examined version or a clarification.
               The broker binds an examination ID to the established scope. */
        attribute examinationId : String[0..1];
        attribute snapshotId : String[0..1];
        attribute scope : String[0..1];
        attribute citedEvidence : String[*];
        attribute gaps : String[*];
        attribute clarification : String[*];
    }

    item def ValidateDrafts :> AgentCall {
        doc /* A fresh invocation submits exact draft contents and identifies
               a broker-owned examination for the same caller and scope.
               Repeat submissions remain distinct in the supplied order. */
        attribute examinationId : String;
        attribute drafts : String[1..*] ordered nonunique;
    }

    item def DraftValidationReply :> WorkflowReply {
        doc /* Ordered receipts from model checks on the exact submissions,
               or clarification if examination could not be established. */
        item receipts : ValidationReply[*] ordered;
        attribute clarification : String[*];
    }
}
