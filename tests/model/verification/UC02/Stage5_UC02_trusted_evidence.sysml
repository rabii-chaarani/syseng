package UC02EvidenceOrderControl {
    private import SysengSystem::Syseng;
    private import SysengUC02Attempt::PlanningRevision;
    private import SysengPlanningTypes::*;
    private import SysengUC02Observations::*;
    private import SysengUC02EvidenceOrder::*;
    private import SysengUC02RuleEvidenceOrder::AcquirePlanningRulesEvidence;

    part system : Syseng;
    item repositoryRevision : PlanningRevision = new PlanningRevision(revisionKey = "revision",
        scenarioNames = ("scenario"), declaredLinks = (), indeterminateOrderFor = (), tasksByIdentity = ());
    item matching : PlanningRevisionObservation = new PlanningRevisionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, requestedKey = "revision", pinnedKey = "immutable", revision = repositoryRevision);
    item absent : PlanningRevisionObservation = new PlanningRevisionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, requestedKey = "revision", pinnedKey = "immutable", revision = ());
    item moved : PlanningRevisionObservation = new PlanningRevisionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, requestedKey = "revision", pinnedKey = "different", revision = ());
    item rule : ConfiguredPlanningRule = new ConfiguredPlanningRule(content = "approved");
    item mapped : ResolvedPlanningRule = new ResolvedPlanningRule(content = "approved", prerequisiteLinks = ());
    item nonempty : PlanningRuleConfigurationObservation = new PlanningRuleConfigurationObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, configurationKey = "cfg", rules = (rule));
    item empty : PlanningRuleConfigurationObservation = new PlanningRuleConfigurationObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, configurationKey = "cfg", rules = ());
    item resolved : PlanningRuleResolutionObservation = new PlanningRuleResolutionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, configurationKey = "cfg", pinnedKey = "immutable", rules = (mapped), blocker = ());
    item incomplete : PlanningRuleResolutionObservation = new PlanningRuleResolutionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, configurationKey = "cfg", pinnedKey = "immutable", rules = (), blocker = ());
    item blocked : PlanningRuleResolutionObservation = new PlanningRuleResolutionObservation(
        status = AcquisitionStatus::established, boundToAdmittedCall = true, configurationKey = "cfg", pinnedKey = "immutable", rules = (), blocker = "unresolvable");

    analysis def CheckRevision {
        doc /* Distinguish moved evidence from an established unavailable revision. */
        subject system : Syseng;
        in item result : PlanningRevisionObservation[0..1];
        action acquire : AcquirePlanningRevisionEvidence {
            in attribute :>> requestedKey = "revision";
            in attribute :>> retainedPin = "immutable";
            in item :>> observation = result;
        }
        return attribute disposition : RevisionDisposition = acquire.revisionDisposition;
    }

    analysis def CheckRules {
        doc /* Check established, empty, blocked and incomplete observations. */
        subject system : Syseng;
        in item config : PlanningRuleConfigurationObservation[0..1];
        in item result : PlanningRuleResolutionObservation[0..1];
        action acquire : AcquirePlanningRulesEvidence {
            in attribute :>> pinnedRevision = "immutable";
            in item :>> configuration = config;
            in item :>> resolution = result;
        }
        return attribute disposition : RulesDisposition = acquire.rulesDisposition;
    }
}
