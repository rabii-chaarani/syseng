//go:build darwin

package projectRecords

import (
	"os"
	"testing"
)

func TestReservedStoreResolvesBeforeParentTraversal(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink("/private/var/db", dir+"/link"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(pilotRecords, dir+"/pending"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dir + "/link/../db/syseng-codebasegraph-needs/records/state.sqlite", dir + "/pending"} {
		if CheckOrdinaryStorePath(path) == nil || CheckOrdinaryStorePath("file:"+path+"?mode=ro") == nil {
			t.Errorf("failed to reserve %s", path)
		}
	}
	if CheckOrdinaryStorePath(dir+"/new.sqlite") != nil {
		t.Fatal("ordinary new database refused")
	}
}

func TestReservedStoreRelativeToLinkedWorkingDirectory(t *testing.T) {
	link := t.TempDir() + "/db"
	if err := os.Symlink("/private/var/db", link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(link)
	t.Setenv("PWD", link)
	if CheckOrdinaryStorePath("syseng-codebasegraph-needs/records/state.sqlite") == nil {
		t.Fatal("relative path did not use the physical working directory")
	}
}
