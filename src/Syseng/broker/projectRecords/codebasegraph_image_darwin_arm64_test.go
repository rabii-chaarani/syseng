//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"os"
	"path/filepath"
	"testing"
)

func TestN1IdenticalImageReplacement(t *testing.T) {
	root := t.TempDir()
	data, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "controller")
	if err = os.WriteFile(path, data, 0555); err != nil {
		t.Fatal(err)
	}
	first, err := n1RoleIdentity(path, os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "replacement")
	if err = os.WriteFile(other, data, 0555); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(other, path); err != nil {
		t.Fatal(err)
	}
	second, err := n1RoleIdentity(path, os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	if first.Hash != second.Hash || first == second {
		t.Fatal("identical code replacement not distinguished")
	}
}
