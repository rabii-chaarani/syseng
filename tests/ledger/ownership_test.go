// Keep the original claim behavior under dependency-derived scheduling.
// An unmet prerequisite prevents a claim, and another agent cannot
// record a completion against the existing owner. Ordinary task
// evidence remains free text and supports an exact completion retry.
package ledger_test

func checkOwnership(f *fixture) {
	f.reject("Waiting for A.implement", "claim", "B.consumer", "--agent", "one")
	f.run("claim", "A.implement", "--agent", "one")
	f.reject("one", "complete", "A.implement", "--agent", "two", "--evidence", "other")
	f.run("complete", "A.implement", "--agent", "one", "--evidence", "ordinary evidence")
	f.run("complete", "A.implement", "--agent", "one", "--evidence", "ordinary evidence")
}
