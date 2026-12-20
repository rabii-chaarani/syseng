package main

// Candidate records the pre-implementation Git commit. The final source
// revision belongs to the independently reviewed receipt. Keeping them
// separate allows an implementation to advance without changing its scope.
type resolutionBinding struct {
	Target, Identity, Criterion, Model, Candidate, Plan, Status string
}

func (r resolutionBinding) matches(t taskView, p proofHeader) bool {
	return r.Target == t.ID && r.Model == p.Model.SHA256 && r.Criterion == fingerprint([]byte(t.Outcome)) &&
		r.validProvenance()
}
