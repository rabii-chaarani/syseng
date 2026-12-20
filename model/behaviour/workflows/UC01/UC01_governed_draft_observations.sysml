package SysengUC01GovernedDraftObservations {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Interface::DraftProposal;
    private import SysengUC01DraftPreparationInterface::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengUC01GovernedDraftCorrelation::UC01PreparedDraftEffect;
    private import SysengUC01DraftEffectInterface::UC01DraftRuleEvidence;
    private import SysengUC01Stage::UC01ReviewCall;

    item def UC01GovernedDraftInvocation {
        doc /* Internal dispatch for an admitted agent attempt and its exact ordered proposal. */
        attribute agentAttemptId : String;
        item caller : AuthenticatedCaller;
        item proposal : DraftProposal;
        item preparation : UC01DraftPreparationRead;
    }

    action def ReadGovernedDraftPreparation {
        doc /* Independently read the continuing project, scoped base, predecessor and
               earlier approvals. Observe the candidate's semantic changes and actual read
               set. Prepare the review call using that history and the same fresh attempt.
               Leave the result absent for unsupported, stale or incomplete observations.
               The agent route never supplies an engineer reply in reviewCall.plan.
               This operation never opens a writer or registers validation. */
        in item invocation : UC01GovernedDraftInvocation;
        out item reviewCall : UC01ReviewCall[0..1];
        out item readSet : UC01DraftReadSet[0..1];
        out attribute designVersion : String[0..1];
        out attribute pendingStages : String[*] ordered;
    }

    action def EvaluateGovernedDraftRules {
        doc /* Evaluate the current independently authenticated complete rule state for the
               observed candidate. Return no rule evidence if the evaluation is incomplete. */
        in item invocation : UC01GovernedDraftInvocation;
        in item reviewCall : UC01ReviewCall;
        out item rules : UC01DraftRuleEvidence[0..1];
    }

    action def PrepareGovernedDraftEffect {
        doc /* Prepare the private successor and reassessment for the same current
               candidate and evaluated rules. Preserve the governed compare inputs. */
        in item invocation : UC01GovernedDraftInvocation;
        in item reviewCall : UC01ReviewCall;
        in item ruleEvidence : UC01DraftRuleEvidence;
        in item readSet : UC01DraftReadSet;
        in attribute designVersion : String;
        out item effect : UC01PreparedDraftEffect[0..1];
    }

    calc def HasCurrentDraftRuleEvidence {
        doc /* A complete authority result is scoped to the retained exact admitted invocation. */
        in ref invocation : UC01GovernedDraftInvocation;
        in ref evaluated : UC01DraftRuleEvidence[0..1];
        return attribute known : Boolean = evaluated->notEmpty() and
            evaluated.agentAttemptId == invocation.agentAttemptId and
            evaluated.authority.projectId == invocation.caller.projectId and
            evaluated.policyRead.invocationId == invocation.preparation.exchange.invocationId and
            evaluated.affectedWork.invocationId == invocation.preparation.exchange.invocationId;
    }
}
