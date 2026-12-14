package SysengUC02TrustedRuleEquality {
    private import NaturalFunctions::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;

    calc def SamePlanningRules {
        doc /* Retain the exact rule content and resolved prerequisite evidence. */
        in item left : ResolvedPlanningRule[*];
        in item right : ResolvedPlanningRule[*];
        return attribute same : Boolean = left->size() == right->size() and SamePlanningRulesAt(left, right, 1);
    }

    calc def SamePlanningRulesAt {
        doc /* Compare corresponding rule instances by their retained content. */
        in item left : ResolvedPlanningRule[*];
        in item right : ResolvedPlanningRule[*];
        in attribute position : Natural;
        return attribute same : Boolean =
            if position > left->size() ? true else
            SamePlanningRule(left#(position), right#(position)) and SamePlanningRulesAt(left, right, position + 1);
    }

    calc def SamePlanningRule {
        doc /* Keep link pairing and order when checking a resolved rule. */
        in item left : ResolvedPlanningRule;
        in item right : ResolvedPlanningRule;
        return attribute same : Boolean =
            left.content == right.content and left.prerequisiteLinks.dependent == right.prerequisiteLinks.dependent and
            left.prerequisiteLinks.prerequisite == right.prerequisiteLinks.prerequisite;
    }
}
