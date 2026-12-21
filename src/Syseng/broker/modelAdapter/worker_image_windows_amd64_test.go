package modeladapter

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsWorkerImagePin(t *testing.T) {
	cli := os.Getenv("SYSENG_WINDOWS_TEST_CLI")
	if cli == "" {
		t.Skip("requires the Windows OpenSysML 0.13.0 CLI fixture")
	}
	t.Setenv(windowsWorkerFlag, "1")
	input, err := os.ReadFile(cli)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	image := filepath.Join(root, "SysML.exe")
	if err := os.WriteFile(image, input, 0600); err != nil {
		t.Fatal(err)
	}
	resolved, err := (Adapter{SysML: filepath.Join(root, "sysml.EXE")}).pinnedSysML()
	if err != nil {
		t.Fatalf("real Windows CLI rejected via case alias: %v", err)
	}
	stdout, stderr, err := runWorker(t.Context(), "", t.TempDir(), resolved, "-version")
	if err != nil || !bytes.Contains(append(stdout, stderr...), []byte("sysml v0.13.0")) {
		t.Fatalf("pinned launch: %s %s %v", stdout, stderr, err)
	}
	if err := os.WriteFile(image, []byte("modified after initial verification"), 0600); err != nil {
		t.Fatal(err)
	}
	requireRefusedImage(t, resolved, "pin")
	if err := os.Remove(image); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cli, image); err != nil {
		t.Fatalf("create reparse point: %v", err)
	}
	requireRefusedImage(t, image, "ordinary file")
}

func requireRefusedImage(t *testing.T, image, reason string) {
	t.Helper()
	stdout, stderr, err := runWorker(t.Context(), "", t.TempDir(), image, "-version")
	if err == nil || !strings.Contains(err.Error(), reason) || len(stdout)+len(stderr) != 0 {
		t.Fatalf("expected %s rejection before launch, got %s %s %v", reason, stdout, stderr, err)
	}
}
