//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestN1RevocationWithoutSQLite(t *testing.T) {
	ctx := t.Context()
	c, inv := n1VerifiedInput(t)
	fs := n1TestDirs(t)
	var order sync.RWMutex
	attempt := make(chan struct{}, 2)
	fs.lock = func(_ context.Context, id first.N1LockID, exclusive bool) (func(), error) {
		if !exclusive {
			order.RLock()
			return order.RUnlock, nil
		}
		attempt <- struct{}{}
		order.Lock()
		return order.Unlock, nil
	}
	if err := fs.createPermit(c.Anchor.Root, inv); err != nil {
		t.Fatal(err)
	}
	if err := fs.saveCandidate(c, inv, func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	if err := fs.commit(ctx, c.Consent.Challenge, inv, func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	select {
	case <-attempt:
	default:
		t.Fatal("no exclusive lease at activation")
	}
	p, _, err := fs.permit()
	if err != nil {
		t.Fatal(err)
	}
	s := &N1Stores{files: fs, candidate: c, inventory: inv, live: func() bool { return true }, lock: func(ctx context.Context) (func(), error) { return fs.lock(ctx, p.Stores.Lock, false) }}
	hold, err := s.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- fs.revoke(ctx) }()
	select {
	case <-attempt:
	case <-time.After(time.Second):
		t.Fatal("no revocation lock")
	}
	if _, err := os.Lstat(filepath.Join(fs.authority, "revoked")); !os.IsNotExist(err) {
		t.Fatal("revocation entered before writer finished")
	}
	hold()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if release, err := s.Acquire(ctx); err == nil || release != nil {
		t.Fatal("effect entered after revocation")
	}
	if err := fs.verifySupplied(c, inv); err == nil {
		t.Fatal("restored state bypassed marker")
	}
}

func TestN1RevokeAfterControllerLoss(t *testing.T) {
	s, _ := testStoreSession(t)
	fs := s.files
	fs.images = func() ([3]n1RoleFile, error) { return [3]n1RoleFile{}, errInstallation }
	if err := fs.revoke(t.Context()); err != nil {
		t.Fatal("lost controller prevented root revocation", err)
	}
	if release, err := s.Acquire(t.Context()); err == nil {
		release()
		t.Fatal("broker still current")
	}
}

func TestN1BrokerObservesRootMarker(t *testing.T) {
	s, _ := testStoreSession(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.WaitRevoked(ctx) }()
	if err := s.files.revoke(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal("broker missed permanent marker", err)
	}
}
