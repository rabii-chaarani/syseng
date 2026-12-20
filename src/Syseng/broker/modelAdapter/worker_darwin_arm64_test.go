package modeladapter

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestMacOSWorkerDefaultsToDisabled(t *testing.T) {
	t.Setenv(macOSWorkerFlag, "")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := runWorker(context.Background(), "", "", executable)
	if err == nil || !strings.Contains(err.Error(), "worker is disabled") || len(stdout)+len(stderr) != 0 {
		t.Fatalf("disabled worker returned %q, %q, %v", stdout, stderr, err)
	}
}
