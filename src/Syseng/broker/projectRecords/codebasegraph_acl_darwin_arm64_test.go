//go:build cgo

package projectRecords

import (
	"os/exec"
	"testing"
)

func TestCodebaseGraphNoGrantIsNotAnEmptyACL(t *testing.T) {
	dir := t.TempDir()
	if !noManagedACL(dir) {
		t.Fatal("fresh private directory has unexpected ACL")
	}
	if out, err := exec.Command("/bin/chmod", "+a", "everyone deny delete", dir).CombinedOutput(); err != nil {
		t.Fatalf("fixture ACL: %v %s", err, out)
	}
	defer func() {
		if err := exec.Command("/bin/chmod", "-N", dir).Run(); err != nil {
			t.Error(err)
		}
	}()
	if !noManagedGrant(dir) || noManagedACL(dir) {
		t.Fatal("pilot parent must require an empty ACL")
	}
}
