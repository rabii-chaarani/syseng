// Split atomic work into preparation and observable acceptance. The parent
// supplies scope from its existing model trace, and its result still records
// the original approved behavior and evidence.
package tasksubtasks

import "strings"

func (s Source) prepare(hasCases bool) Step {
	step := Step{ID: s.stepID("prepare"), Label: "Pin the inputs and evidence sources", Acceptance: s.behavior()}
	switch {
	case strings.HasSuffix(s.ID, ".UC02SaveReceipts.verify"):
		step.Label = "Freeze the receipt build and profile inventory"
		step.Acceptance += " Use one identity for the approved windows before commit, between commit and publication, and between publication and receipt."
	case s.Phase == "red":
		step.Label = "Prepare the scoped Red fixture"
	case s.Phase == "green" && !hasCases:
		step.Label = "Implement the approved behavior"
	case s.Phase == "green":
		step.Label = "Pin the candidate and paired Red fixture"
	}
	return step
}

// check supplies a focused observation even when the parent has one criterion.
func (s Source) check() Step {
	return s.criterionStep(criterion{key: "check", label: "the approved behavior", acceptance: s.behavior()})
}
