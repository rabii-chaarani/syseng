//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestN1PatchRejectsExtraACL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if !n1PlainPatch(f.Fd()) {
		t.Fatal("refused plain file")
	}
	if out, err := exec.Command("/bin/chmod", "+a", "everyone deny write", path).CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	if n1PlainPatch(f.Fd()) {
		t.Fatal("accepted unexpected file ACL")
	}
}
