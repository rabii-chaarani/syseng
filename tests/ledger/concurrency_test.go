// Race independent CLI processes against a single SQLite file. Each
// process gets its own connection and must serialize its decision with
// the competing writer. The outcomes must agree regardless of which
// process acquires the write reservation first.
// A status read would be insufficient here, since both workers could
// see the same pending task before either request begins.
package ledger_test

import "sync"

func checkConcurrentClaims(f *fixture) {
	if successful(f, []string{"claim", "A.implement", "--agent", "one"},
		[]string{"claim", "A.implement", "--agent", "two"}) != 1 {
		f.t.Fatal("exactly one independent process must acquire the claim")
	}
}

func checkClaimVersusAmendment(f *fixture) {
	if successful(f, []string{"claim", "WindowsX64.verify", "--agent", "one"},
		[]string{"add-native-receipt-checks"}) != 1 {
		f.t.Fatal("either installation or the existing full-verifier claim may succeed")
	}
}

func successful(f *fixture, commands ...[]string) int {
	var wait sync.WaitGroup
	results := make(chan error, len(commands))
	for _, args := range commands {
		wait.Go(func() { results <- fixtureCommand(f, args...).Run() })
	}
	wait.Wait()
	close(results)
	count := 0
	for err := range results {
		if err == nil {
			count++
		}
	}
	return count
}
