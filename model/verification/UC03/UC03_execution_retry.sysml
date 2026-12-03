package SysengUC03VerificationRetry {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::notEmpty;
    private import SysengSystem::Syseng;
    private import SysengUC03VerificationExamples::*;
    private import SysengUC03VerificationObservation::ObserveSubmission;
    private import SysengUC03VerificationExecutionComparison::RepliesMatch;
    private import VerificationCases::VerdictKind;

    item def RetryExample {
        doc /* The blocked submission and a changed submission with its own expected reply. */
        item initial : VerificationExample;
        item corrected : VerificationExample;
    }

    analysis def CheckRetryUsesNewSubmission {
        doc /* Observe the initial failure and a new reply from the corrected inputs. */
        subject system : Syseng;
        in item pair : RetryExample;
        out item initialReply : ReplyObservation;
        out item correctedReply : ReplyObservation;
        out attribute captureComplete : Boolean;
        objective { doc /* Compare each result to the request that produced it. */ }

        first start;
        then action firstSubmission : ObserveSubmission { in item :>> example = pair.initial; }
        then action secondSubmission : ObserveSubmission { in item :>> example = pair.corrected; }
        then action record {
            assign initialReply := firstSubmission.observedReply;
            assign correctedReply := secondSubmission.observedReply;
            assign captureComplete := initialReply->notEmpty() and correctedReply->notEmpty();
        }
        then done;
        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if initialReply.hasFailure and RepliesMatch(initialReply, pair.initial.expected)
                and RepliesMatch(correctedReply, pair.corrected.expected)
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification04 from SysengUC03Verification::VerifyRetryUsesNewSubmission
        to CheckRetryUsesNewSubmission;
}
