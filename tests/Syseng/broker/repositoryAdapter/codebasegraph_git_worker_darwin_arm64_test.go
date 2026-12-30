//go:build syseng_codebasegraph && darwin && arm64 && cgo

package repositoryAdapter_test

import (
	"errors"
	"os"
	"testing"

	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

func TestCodebaseGraphReaderRejectsUninstalledState(t *testing.T) {
	allInstalled := true
	for _, path := range []string{
		"/private/var/db/syseng-codebasegraph-install/git",
		"/private/var/db/syseng-codebasegraph-needs/model.git",
		"/private/var/db/syseng-codebasegraph-needs/scratch",
	} {
		if _, err := os.Lstat(path); err == nil {
			t.Skip("the protected codebaseGraph installation is present")
		} else if errors.Is(err, os.ErrNotExist) {
			allInstalled = false
		} else {
			t.Fatalf("inspect protected codebaseGraph path %q: %v", path, err)
		}
	}
	if allInstalled {
		t.Skip("the protected codebaseGraph installation is present")
	}
	reader, err := repositoryAdapter.NewCodebaseGraphReader()
	if err == nil || reader != nil {
		t.Fatalf("uninstalled codebaseGraph state returned reader=%v, err=%v; want refusal", reader, err)
	}
}
