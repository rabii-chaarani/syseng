package main

import "testing"

func TestResolutionApproval(t *testing.T) {
	const parent = "DesignControl.UC01.workingDraftSource.red"
	const schedule = "Resolve." + parent + ".64d71eaaa138003d"
	const first = "Resolve." + schedule + ".74ee82aff4e0c538"
	const sibling = "Resolve." + parent + ".34d11fe748318c9c"

	f := newApprovalFixture(t)
	f.setup(parent, schedule, first, sibling)
	for _, id := range []string{first, schedule} {
		t.Run(id, func(t *testing.T) {
			f.T = t
			f.prepare(id)
			evidence, grant := f.verifyGrant()
			f.verifyFailures(evidence, grant)
			current, snap := f.current, f.snap
			if acceptsModel(f.tx, id, current, snap) || acceptsModel(f.tx, sibling, current, snap) || !acceptsModel(f.tx, parent, f.old, snap) {
				t.Fatal("wider model approval")
			}
		})
	}
}
