package SysengUC02RuleEvidenceOrder {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Observations::*;
    private import SysengUC02EvidenceOrder::RulesDisposition;

    calc def CompleteRuleEvidence {
        doc /* Check correspondence without treating an incomplete response as a rule blocker. */
        in item configured : ConfiguredPlanningRule[*];
        in item resolved : ResolvedPlanningRule[*];
        return attribute complete : Boolean =
            configured->forAll { in rule : ConfiguredPlanningRule;
                configured->select { in c : ConfiguredPlanningRule; c.content == rule.content }->size() ==
                resolved->select { in r : ResolvedPlanningRule; r.content == rule.content }->size()
            } and resolved->forAll { in r : ResolvedPlanningRule;
                configured->exists { in rule : ConfiguredPlanningRule; rule.content == r.content }
            };
    }

    action def AcquirePlanningRulesEvidence {
        doc /* Read current configuration only after selections resolve.
               Resolve that exact configuration against the verified model pin. */
        in attribute pinnedRevision : String;
        in item configuration : PlanningRuleConfigurationObservation[0..1];
        in item resolution : PlanningRuleResolutionObservation[0..1];
        out attribute rulesDisposition : RulesDisposition = RulesDisposition::aborted;
        out item configured : ConfiguredPlanningRule[*];
        out item resolved : ResolvedPlanningRule[*];
        out attribute blocker : String[0..1];
        first start;
        then action readCurrentConfiguration {
            out attribute established : Boolean =
                if configuration->isEmpty() ? false else
                configuration.boundToAdmittedCall and configuration.status == AcquisitionStatus::established and configuration.configurationKey != "";
        }
        then configurationRoute;
        decide configurationRoute;
        if not readCurrentConfiguration.established then done;
        if configuration.rules->isEmpty() then reportEmptyConfiguration;
        else verifyRuleResolution;
        action reportEmptyConfiguration { assign rulesDisposition := RulesDisposition::emptyConfiguration; }
        then done;
        action verifyRuleResolution {
            out attribute matches : Boolean =
                if resolution->isEmpty() ? false else
                resolution.boundToAdmittedCall and resolution.status == AcquisitionStatus::established and
                resolution.configurationKey == configuration.configurationKey and
                resolution.pinnedKey == pinnedRevision and
                (if resolution.blocker->notEmpty() ? resolution.blocker != ""
                 else CompleteRuleEvidence(configuration.rules, resolution.rules));
        }
        then resolutionRoute;
        decide resolutionRoute;
        if verifyRuleResolution.matches then acceptRuleEvidence;
        else done;
        action acceptRuleEvidence {
            assign configured := configuration.rules;
            assign resolved := resolution.rules;
            assign blocker := resolution.blocker;
            assign rulesDisposition := if resolution.blocker->notEmpty() ?
                RulesDisposition::blockedResolution else RulesDisposition::ready;
        }
        then done;
    }
}
