package SysengUC15RetryVerificationExecution {
    private import ScalarValues::String;
    private import SysengSystem::Syseng;
    private import SysengUC15Workflow::EnforceOperationWorkflow;
    private import SysengUC15VerificationExecution::VerificationExample;
    private import SysengVerificationExecution::SameSequence;
    private import VerificationCases::VerdictKind;

    item def RetryExample {
        doc /* A blocked attempt followed by a differently identified retry. */
        item initial : VerificationExample;
        item retried : VerificationExample;
    }

    analysis def CheckRetryUsesCurrentEnforcementConditions {
        doc /* Exercise both attempts and check the retry against its own observed conditions. */
        subject system : Syseng;
        in item example : RetryExample;
        out attribute initialDecision : String;
        out attribute retryDecision : String;
        out attribute observedRetry : String;
        out attribute retryOutcomes : String[*] ordered nonunique;
        objective { doc /* Check that the retry receives and uses its own admission decision. */ }

        first start;
        then action initial : EnforceOperationWorkflow {
            in item :>> attempt = example.initial.attempt;
            in item :>> effects = example.initial.effects;
        }
        then action retry : EnforceOperationWorkflow {
            in item :>> attempt = example.retried.attempt;
            in item :>> effects = example.retried.effects;
        }
        then action observe {
            assign initialDecision := initial.decision;
            assign retryDecision := retry.decision;
            assign observedRetry := retry.replyTo;
            assign retryOutcomes := retry.effectOutcomes;
        }
        then done;
        return verdict : VerdictKind = if initial.replyTo == example.initial.expected.replyTo
            and initialDecision == example.initial.expected.decision
            and SameSequence(initial.effectOutcomes, example.initial.expected.effectOutcomes)
            and observedRetry == example.retried.expected.replyTo and observedRetry != initial.replyTo
            and retryDecision == example.retried.expected.decision
            and SameSequence(retryOutcomes, example.retried.expected.effectOutcomes)
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification04 from SysengUC15Verification::VerifyRetryUsesCurrentEnforcementConditions
        to CheckRetryUsesCurrentEnforcementConditions;
}
