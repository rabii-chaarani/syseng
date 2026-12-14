// Keep the original claim behavior under dependency-derived scheduling.
// An unmet prerequisite prevents a claim, and another agent cannot
// record a completion against the existing owner. Ordinary task
// evidence remains free text and supports an exact completion retry.
package ledger_test

func checkOwnership(f *fixture) {
	rejectFixture(f, "Waiting for A.implement", "claim", "B.consumer", "--agent", "one")
	runFixture(f, "claim", "A.implement", "--agent", "one")
	rejectFixture(f, "one", "complete", "A.implement", "--agent", "two", "--evidence", "other")
	runFixture(f, "complete", "A.implement", "--agent", "one", "--evidence", "ordinary evidence")
	runFixture(f, "complete", "A.implement", "--agent", "one", "--evidence", "ordinary evidence")
}
