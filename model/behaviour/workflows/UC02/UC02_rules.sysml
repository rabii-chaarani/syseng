package SysengUC02Rules {
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import ScalarValues::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::*;
    private import SysengPlanningTypes::*;

    action def ResolveRulesForRequest {
        doc /* Resolve the complete current configuration or reply to the caller
               with the reason planning cannot continue under this ID. */
        in item receipt : PlanningCallResult;
        in item attempt : PlanningAttempt;
        out item rules : ResolvedPlanningRule[*];
        action resolveCurrentRules {
            doc /* Read the engineer's current configuration. Resolve the whole set
                   against the pinned revision on each initial attempt or rule retry. */
            out attribute configured : Boolean = attempt.configuredRules->notEmpty();
            out attribute allResolved : Boolean = attempt.ruleBlocker->isEmpty() and
                attempt.configuredRules->forAll { in rule : ConfiguredPlanningRule;
                    attempt.resolvedRules->exists { in r : ResolvedPlanningRule; r.content == rule.content }
                } and
                attempt.resolvedRules->forAll { in r : ResolvedPlanningRule;
                    attempt.configuredRules->exists { in rule : ConfiguredPlanningRule; rule.content == r.content }
                };
            out item resolved : ResolvedPlanningRule[*] = attempt.resolvedRules;
        }
        action replyConfigureRules {
            doc /* Return the ID and recommend configuring rules. Keep open without a plan. */
            assign receipt.outcome := "configureRules";
            assign receipt.details := "Configure planning rules.";
            assign receipt.pending := CallRoute::ruleRetry;
        }
        action replyRuleBlocker {
            doc /* Return the ID and resolution blocker. Keep open without a plan. */
            assign receipt.outcome := "ruleBlocker";
            assign receipt.details := if attempt.ruleBlocker->notEmpty() ? attempt.ruleBlocker
                else "Resolved rules do not match the configured rules.";
            assign receipt.pending := CallRoute::ruleRetry;
        }
        first start then resolveCurrentRules;
        succession first resolveCurrentRules then ruleRoute;
        decide ruleRoute;
        if not resolveCurrentRules.configured then replyConfigureRules;
        if resolveCurrentRules.configured and not resolveCurrentRules.allResolved then replyRuleBlocker;
        else useRules;
        succession first replyConfigureRules then ruleFailure;
        succession first replyRuleBlocker then ruleFailure;
        action useRules { assign rules := resolveCurrentRules.resolved; } then done;
        merge ruleFailure;
        then action withholdRules { assign rules := (); }
        then done;
    }
}
