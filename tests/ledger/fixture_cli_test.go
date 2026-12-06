// Exercise the same binary and SQLite transactions that agents use.
// The helper treats a nonzero exit as a failure for commands expecting
// a result and preserves stderr in the diagnostic. For expected errors,
// require both a nonzero exit and the intended explanation. Reading
// an arbitrary command failure as a pass would hide a broken fixture.
// Every command receives the isolated database path explicitly.

package ledger_test

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func fixtureCommand(f *fixture, args ...string) *exec.Cmd {
	return exec.Command(f.binary, append([]string{"--db", f.path}, args...)...)
}

func runFixture(f *fixture, args ...string) []byte {
	f.t.Helper()
	output, err := fixtureCommand(f, args...).CombinedOutput()
	if err != nil {
		f.t.Fatalf("%v: %v\n%s", args, err, output)
	}
	return output
}

func rejectFixture(f *fixture, want string, args ...string) {
	f.t.Helper()
	output, err := fixtureCommand(f, args...).CombinedOutput()
	if err == nil || !strings.Contains(string(output), want) {
		f.t.Fatalf("%v should fail with %q, got %v and %s", args, want, err, output)
	}
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}
