//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"golang.org/x/sys/unix"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestN1PrivateHandoff(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires reviewed private inventory")
	}
	inv, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"commit", "revoked", "candidate-lost", "peer-lost", "receipt-lost", "shutdown", "retry"} {
		t.Run(mode, func(t *testing.T) { n1HandoffCase(t, inv, mode) })
	}
}

func n1TestDirs(t *testing.T) n1AuthorityFiles {
	fs := n1AuthorityFiles{stores: func() (n1StorePins, error) { return n1StorePins{Lock: first.N1LockID{Ino: 1}}, nil },
		lock: func(context.Context, first.N1LockID, bool) (func(), error) { return func() {}, nil }, images: func() ([3]n1RoleFile, error) {
			return [3]n1RoleFile{{Hash: "installer"}, {Hash: "controller"}, {Hash: "engineer"}}, nil
		}, install: t.TempDir(), authority: t.TempDir(), controller: t.TempDir(), adminID: os.Geteuid(), controllerID: os.Geteuid(), adminGroup: os.Getegid(), controllerGroup: os.Getegid(), boot: n1BootID}
	for _, dir := range []string{fs.install, fs.authority, fs.controller} {
		if err := os.Chown(dir, -1, os.Getegid()); err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0755)
		if dir == fs.controller {
			mode = 0700
		}
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
	}
	return fs
}

func n1HandoffPair(t *testing.T) (*net.UnixConn, *net.UnixConn) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	conn := func(fd int) *net.UnixConn {
		f := os.NewFile(uintptr(fd), "handoff")
		c, err := net.FileConn(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		if err = c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		return c.(*net.UnixConn)
	}
	return conn(fds[0]), conn(fds[1])
}

func n1HandoffCase(t *testing.T, inv []byte, mode string) {
	fs := n1TestDirs(t)
	if err := os.WriteFile(filepath.Join(fs.controller, "expected.json"), inv, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var lost atomic.Bool
	current := func() bool {
		if mode == "receipt-lost" {
			if _, err := os.Lstat(filepath.Join(fs.authority, "current")); err == nil {
				return false
			}
		}
		return !lost.Load()
	}
	parent, child := n1HandoffPair(t)
	done := make(chan error, 1)
	go func() {
		err := fs.supervise(ctx, parent, inv, current)
		if err != nil {
			parent.Close()
		}
		done <- err
	}()
	c, err := fs.commission(ctx, child, inv, current)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	p, err := c.Begin(ctx, current)
	if err != nil {
		t.Fatal(err)
	}
	key, engineer, _ := ed25519.GenerateKey(nil)
	consent := CodebaseGraphConsent{Challenge: p.Challenge(), EngineerKey: key}
	msg, _ := consent.PolicyMessage()
	candidate, err := p.Candidate(key, ed25519.Sign(engineer, msg))
	if err != nil {
		t.Fatal(err)
	}
	switch mode {
	case "revoked":
		err = os.WriteFile(filepath.Join(fs.authority, "revoked"), nil, 0444)
	case "candidate-lost":
		err = os.WriteFile(filepath.Join(fs.controller, "candidate"), []byte("existing"), 0600)
	case "peer-lost":
		lost.Store(true)
	case "shutdown":
		cancel()
	}
	if err != nil {
		t.Fatal(err)
	}
	err = c.Publish(ctx, candidate, p.Current)
	child.Close()
	adminErr := <-done
	saved, readErr := fs.readCurrent(inv)
	if mode == "commit" || mode == "retry" || mode == "receipt-lost" {
		if mode == "receipt-lost" && err == nil {
			t.Fatal("confirmation survived lost peer")
		}
		if (mode != "receipt-lost" && (err != nil || adminErr != nil)) || readErr != nil || !bytes.Equal(saved.Package, candidate.Package) {
			t.Fatalf("incomplete enrollment %v %v %v", err, adminErr, readErr)
		}
		if mode == "retry" && c.Publish(ctx, candidate, current) == nil {
			t.Fatal("second publication")
		}
		if mode == "receipt-lost" {
			c.Close()
			if _, err := fs.readCurrent(inv); err != nil {
				t.Fatal("no independently readable status", err)
			}
		}
	} else if err == nil || adminErr == nil || readErr == nil {
		t.Fatal("lost authority produced enrollment")
	}
}
