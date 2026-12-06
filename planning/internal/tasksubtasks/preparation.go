// Atomic and case-owned work use the same preparation ordering. Keeping
// one common input step binds all case observations to the same fixture.
package tasksubtasks

func (s Source) scopedSteps(criteria []criterion) []Step {
	observations := s.criterionSteps(criteria)
	if len(criteria) == 0 {
		observations = []Step{s.check()}
	}
	return withPreparation(s.prepare(len(criteria) != 0), observations)
}

// withPreparation gives every observation a direct edge to its shared inputs.
func withPreparation(preparation Step, observations []Step) []Step {
	for i := range observations {
		observations[i].Prerequisites = []string{preparation.ID}
	}
	return append([]Step{preparation}, observations...)
}
