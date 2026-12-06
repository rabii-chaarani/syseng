// Build the command under test before running fixtures. A private
// executable lets independent subprocesses exercise the same revision
// and avoids using a binary installed in the shared workspace.
// The module lock must already contain the dependencies used here.
package ledger_test

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func buildCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "ledger")
	cmd := exec.Command("go", "build", "-mod=readonly", "-o", binary, "./planning/task-ledger")
	cmd.Dir = filepath.Join("..", "..")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build Go ledger: %v\n%s", err, output)
	}
	return binary
}
