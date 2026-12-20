// Subtasks follow the approved case ownership and phase. Preparation is a
// distinct step when the observation needs pinned inputs or a shared fixture.
// Explicit native slices each carry their own testable outcome.
package tasksubtasks

func (s Source) group(red Source) []Step {
	if steps := s.evidenceSteps(); steps != nil {
		return steps
	}
	if criteria := s.nativeCriteria(); criteria != nil {
		return s.criterionSteps(criteria)
	}
	return s.scopedSteps(s.caseCriteria(red))
}

func (s Source) criterionSteps(criteria []criterion) []Step {
	steps := make([]Step, 0, len(criteria))
	for _, c := range criteria {
		steps = append(steps, s.criterionStep(c))
	}
	return steps
}
