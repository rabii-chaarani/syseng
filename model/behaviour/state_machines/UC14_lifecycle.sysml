package SysengUC14Lifecycle {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC14Examination::Examination;
    private import SysengUC14Validation::*;
    private import SysengUC14Workflow::ModelExistingCodebaseWorkflow;

    item def ModellingInvocation {
        doc /* One scoped examination and the draft submissions in review order. */
        ref examination : Examination;
        ref submissions : Submission[*] ordered;
    }

    item def CompletedRun {
        doc /* The three workflow outputs captured together on completion. */
        ref evidence : Examination[0..1];
        attribute clarification : String[*];
        ref presentations : ValidationReply[*] ordered;
    }

    state def UC14InvocationLifecycle {
        doc /* One workflow execution over the dispatched transcript. Clarification
               starts a fresh instance. Review delivery records presentations. */
        ref currentRequest : ModellingInvocation[0..1];
        ref result : CompletedRun[0..1];

        entry; then ready;
        state ready;
        transition dispatch first ready accept request : ModellingInvocation
            do action { assign currentRequest := request; } then running;
        state running {
            do action execute {
                first start;
                then action run : ModelExistingCodebaseWorkflow {
                    in item :>> examination = currentRequest.examination;
                    in item :>> submissions = currentRequest.submissions;
                }
                then action captureOutputs {
                    assign result := new CompletedRun(evidence = run.evidence,
                        clarification = run.clarification, presentations = run.presentations);
                }
                then done;
            }
        }

        transition block first running accept when result->notEmpty()
            if result.evidence->isEmpty() then blocked;
        transition returnEvidence first running accept when result->notEmpty()
            if result.evidence->notEmpty() and result.presentations->isEmpty() then evidenceReturned;
        transition deliver first running accept when result->notEmpty()
            if result.evidence->notEmpty() and result.presentations->notEmpty() then reviewDelivered;
        state blocked;
        state evidenceReturned;
        state reviewDelivered;
    }

    dependency from UC14InvocationLifecycle::block to SysengUC14Verification::VerifyBlockedCodebaseExamination;
    dependency from UC14InvocationLifecycle::returnEvidence, UC14InvocationLifecycle::deliver
        to SysengUC14Verification::VerifyScopedImplementationEvidence,
           SysengUC14Verification::VerifyPartialImplementationEvidence;
    dependency from UC14InvocationLifecycle::deliver to SysengUC14Verification::VerifySubmittedDraftValidationResult;
}
