//go:build syseng_codebasegraph && darwin && arm64 && cgo

package firstneeds

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestN1EffectLockUsesIndependentCloseOnExecDescriptions(t *testing.T) {
	dir, id, owner, group := n1EffectTestFile(t)
	one, got, err := inspectN1EffectAt(dir, nil, owner, group)
	if err != nil {
		t.Fatal(err)
	}
	defer one.Close()
	two, gotAgain, err := inspectN1EffectAt(dir, nil, owner, group)
	if err != nil {
		t.Fatal(err)
	}
	defer two.Close()
	if got != id || gotAgain != id || one.Fd() == two.Fd() {
		t.Fatalf("lock opens were not independently pinned: first=%+v second=%+v", got, gotAgain)
	}
	flags, err := unix.FcntlInt(one.Fd(), unix.F_GETFD, 0)
	if err != nil || flags&unix.FD_CLOEXEC == 0 {
		t.Fatalf("effect lock descriptor is inheritable: flags=%#x err=%v", flags, err)
	}
}

func TestN1EffectLockSharedInterleavingCancellationAndRelease(t *testing.T) {
	dir, id, owner, group := n1EffectTestFile(t)
	first, err := lockN1EffectAt(t.Context(), dir, id, false, owner, group)
	if err != nil {
		t.Fatal(err)
	}
	second, err := lockN1EffectAt(t.Context(), dir, id, false, owner, group)
	if err != nil {
		first()
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	waiting := make(chan error, 1)
	go func() {
		release, err := lockN1EffectAt(ctx, dir, id, true, owner, group)
		if release != nil {
			release()
		}
		waiting <- err
	}()
	assertN1EffectWaits(t, waiting)
	first()
	first()
	assertN1EffectWaits(t, waiting)
	cancel()
	select {
	case err := <-waiting:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled acquisition returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled lock acquisition did not return")
	}

	second()
	second()
	release, err := lockN1EffectAt(t.Context(), dir, id, true, owner, group)
	if err != nil {
		t.Fatal(err)
	}
	release()
	release()
}

func TestN1EffectLockRefusesReplacementOfPinnedPath(t *testing.T) {
	dir, id, owner, group := n1EffectTestFile(t)
	hold, err := lockN1EffectAt(t.Context(), dir, id, false, owner, group)
	if err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(dir, "effect.lock")
	oldPath := filepath.Join(dir, "effect.old")
	if err := os.Rename(lockPath, oldPath); err != nil {
		hold()
		t.Fatal(err)
	}
	createN1EffectTestFile(t, lockPath)
	if release, err := lockN1EffectAt(t.Context(), dir, id, false, owner, group); err == nil {
		release()
		hold()
		t.Fatal("acquired a replacement lock inode")
	}
	hold()
}

func TestN1EffectLockRequiresExactRoles(t *testing.T) {
	for _, test := range []struct {
		uid, gid  int
		exclusive bool
		allowed   bool
	}{
		{0, 0, true, true},
		{0, 461, true, true},
		{461, 461, false, true},
		{461, 20, false, false},
		{501, 461, false, false},
		{461, 461, true, false},
		{501, 20, true, false},
	} {
		if allowed := n1EffectRoleAllowed(test.uid, test.gid, test.exclusive); allowed != test.allowed {
			t.Errorf("role %d:%d exclusive=%t allowed=%t, want %t", test.uid, test.gid, test.exclusive, allowed, test.allowed)
		}
	}
}

func assertN1EffectWaits(t *testing.T, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		t.Fatalf("lock acquisition did not wait: %v", err)
	case <-time.After(25 * time.Millisecond):
	}
}

func n1EffectTestFile(t *testing.T) (string, N1LockID, uint32, uint32) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "authority")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	clearN1EffectTestACL(t, dir)
	if err := os.Chmod(dir, 0o710); err != nil {
		t.Fatal(err)
	}
	createN1EffectTestFile(t, filepath.Join(dir, "effect.lock"))
	var directory, lock unix.Stat_t
	if err := unix.Lstat(dir, &directory); err != nil {
		t.Fatal(err)
	}
	if err := unix.Lstat(filepath.Join(dir, "effect.lock"), &lock); err != nil {
		t.Fatal(err)
	}
	owner, group := directory.Uid, directory.Gid
	if owner != lock.Uid || group != lock.Gid {
		t.Fatalf("fixture owner changed between directory and file: dir=%d:%d file=%d:%d", owner, group, lock.Uid, lock.Gid)
	}
	file, id, err := inspectN1EffectAt(dir, nil, owner, group)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return dir, id, owner, group
}

func createN1EffectTestFile(t *testing.T, path string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	clearN1EffectTestACL(t, path)
	if err := os.Chmod(path, 0o440); err != nil {
		t.Fatal(err)
	}
}

func clearN1EffectTestACL(t *testing.T, path string) {
	t.Helper()
	if output, err := exec.Command("/bin/chmod", "-N", path).CombinedOutput(); err != nil {
		t.Fatalf("clear inherited test ACL: %s %v", output, err)
	}
}
