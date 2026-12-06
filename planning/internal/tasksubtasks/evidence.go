// Evidence aggregation has its own observable outcome. Case references and
// endpoint children identify evidence to check against the parent's scope.
// Historical endpoint aggregates derive their role from recorded prerequisites.
package tasksubtasks

import "strings"

func (s Source) evidenceSteps() []Step {
	if s.Phase == "green" && (s.EndpointAggregate || strings.HasPrefix(s.Label, "Aggregate: ")) {
		return s.reviewSteps("Confirm the endpoint Greens", "Check the recorded endpoint Green prerequisites at the approved revision.",
			"Recheck the original Red acceptance", s.behavior())
	}
	if s.ID == "Syseng.integrated-evidence" {
		return s.reviewSteps("Confirm both native build identities", "Reconcile the two exact previously verified native builds and the approved model pin.",
			"Link the accepted observations", s.behavior())
	}
	return nil
}

func (s Source) reviewSteps(prepareLabel, prepareAcceptance, checkLabel, checkAcceptance string) []Step {
	prepare := Step{ID: s.stepID("prepare"), Label: prepareLabel, Acceptance: prepareAcceptance}
	check := Step{ID: s.stepID("review"), Label: checkLabel, Acceptance: checkAcceptance}
	return withPreparation(prepare, []Step{check})
}
