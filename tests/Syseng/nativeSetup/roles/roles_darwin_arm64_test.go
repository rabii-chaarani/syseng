//go:build syseng_role_readiness

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestReadinessRoles(t *testing.T) {
	if os.Getuid() != 501 {
		t.Fatal("use the approved foreground login")
	}
	t.Chdir("../../../..")
	dest, err := os.MkdirTemp("/private/tmp", "roles-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dest); err != nil {
			t.Error(err)
		}
	})
	compile := func() ([]byte, error) {
		return exec.Command("go", "run", "./tests/Syseng/nativeSetup/roles", dest).CombinedOutput()
	}
	if out, err := compile(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	before := identities(t, dest)
	if before[0] == before[1] {
		t.Fatal("identical binaries")
	}
	for _, role := range []string{"dispatch", "host"} {
		app := filepath.Join(dest, role)
		if out, err := exec.Command("/usr/bin/codesign", "--verify", "--strict", "-R", `=identifier "local.syseng.`+role+`-407"`, app).CombinedOutput(); err != nil {
			t.Fatalf("identity %v %s", err, out)
		}
		detail, err := exec.Command("/usr/bin/codesign", "-dvvv", app).CombinedOutput()
		if err != nil || !bytes.Contains(detail, []byte("runtime")) {
			t.Fatalf("runtime %v %s", err, detail)
		}
		for _, args := range [][]string{nil, {"--role", role}, {"--authority", "forged"}} {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			cmd := exec.CommandContext(ctx, app, args...)
			stdout, err := cmd.Output()
			cancel()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 77 || len(stdout) != 0 {
				t.Fatalf("%s %v: got %v %q, want silent exit 77", role, args, err, stdout)
			}
		}
	}
	if out, err := compile(); err == nil || !bytes.Contains(out, []byte("Require an empty, private build directory")) || identities(t, dest) != before {
		t.Fatal("accepted overwrite or changed installed bytes")
	}
}

func identities(t *testing.T, dir string) [2][32]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 || entries[0].Name() != "dispatch" || entries[1].Name() != "host" {
		t.Fatalf("unexpected roles %v %v", entries, err)
	}
	var ids [2][32]byte
	for i, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = sha256.Sum256(data)
	}
	return ids
}
