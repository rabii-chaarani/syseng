//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"os"
	"path/filepath"
	"testing"
)

func TestN1NoRecreationFromPartialState(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires private reviewed inventory")
	}
	inv, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"current", "permit", "registration", "candidate", "revoked", ".pending-interrupted"} {
		t.Run(name, func(t *testing.T) {
			fs := n1TestDirs(t)
			if err := os.WriteFile(filepath.Join(fs.controller, "expected.json"), inv, 0600); err != nil {
				t.Fatal(err)
			}
			parent, child := n1HandoffPair(t)
			where := fs.authority
			if name == "registration" {
				where = fs.install
			}
			if name == "candidate" || name == ".pending-interrupted" {
				where = fs.controller
			}
			if err := os.WriteFile(filepath.Join(where, name), []byte("prior"), 0600); err != nil {
				t.Fatal(err)
			}
			// Leave the peer live. A non-permit response must not mask an early write.
			if _, err := parent.Write([]byte{0}); err != nil {
				t.Fatal(err)
			}
			_, _ = fs.commission(t.Context(), child, inv, func() bool { return true })
			if _, err := os.Lstat(filepath.Join(fs.controller, "issuer")); !os.IsNotExist(err) {
				t.Fatal("generated an issuer key for a partial or previously used installation")
			}
		})
	}
}
