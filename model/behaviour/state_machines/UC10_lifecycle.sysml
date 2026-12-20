package SysengUC10Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC10Attempt::*;
    private import SysengUC10Evidence::*;
    private import SysengUC10Workflow::VerifyLinkedBehaviourWorkflow;

    item def VerificationInvocation {
        doc /* The engineer's selection and boundary evidence for this attempt. */
        attribute behaviour : String;
        attribute caseId : String;
        ref resolutions : ResolutionEvidence[1..*];
        ref runner : RunnerEvidence;
    }

    state def VerificationAttemptLifecycle {
        doc /* Each invocation owns a fresh instance and retains exactly the reply
               from its completed workflow. A later attempt owns a separate instance. */
        ref invocation : VerificationInvocation;
        ref reply : VerificationReply[0..1];

        entry; then verifying;
        state verifying {
            do action evaluate {
                first start;
                then action run : VerifyLinkedBehaviourWorkflow {
                    in attribute :>> selectedBehaviour = invocation.behaviour;
                    in attribute :>> selectedCase = invocation.caseId;
                    in item :>> resolutions = invocation.resolutions;
                    in item :>> runner = invocation.runner;
                }
                then action retainReply { assign reply := run.reply; }
                then done;
            }
        }

        transition pass first verifying
            if reply->notEmpty() and reply.verdict == VerificationVerdict::passed then passed;
        transition fail first verifying
            if reply->notEmpty() and reply.verdict == VerificationVerdict::failed then failed;
        transition concludeInconclusive first verifying
            if reply->notEmpty() and reply.verdict == VerificationVerdict::inconclusive then inconclusive;
        state passed;
        state failed;
        state inconclusive;
    }

    dependency from VerificationAttemptLifecycle::verifying::evaluate::run
        to SysengUC10Verification::VerifyExecutableCheckTargetsLinkedBehaviour;
    dependency from VerificationAttemptLifecycle::pass, VerificationAttemptLifecycle::fail
        to SysengUC10Verification::VerifyConclusiveVerdictAndExecutionProvenance;
    dependency from VerificationAttemptLifecycle::concludeInconclusive
        to SysengUC10Verification::VerifyInconclusiveVerdictAndAvailableEvidence;
}
