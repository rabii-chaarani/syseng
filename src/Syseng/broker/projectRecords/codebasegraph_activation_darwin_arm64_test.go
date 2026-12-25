//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestN1StoreCreationGrant(t *testing.T) {
	for _, mode := range []string{"active", "expired", "different-session", "different-manifest", "installer-lost", "sql-failure", "copied-grant"} {
		t.Run(mode, func(t *testing.T) { exerciseN1Grant(t, mode) })
	}
}

func exerciseN1Grant(t *testing.T, mode string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	session := &N1Stores{spec: pilotTestPaths(testPilotRoot)}
	var authorized, entered int
	grant := &n1Creation{used: new(atomic.Bool), session: session, manifest: n1Manifest(session.spec), consume: func(context.Context) error {
		authorized++
		if mode == "installer-lost" {
			return errors.New("closed")
		}
		return nil
	}}
	duplicate := *grant
	if mode == "expired" {
		cancel()
	}
	if mode == "different-session" {
		grant.session = &N1Stores{spec: session.spec}
	}
	if mode == "different-manifest" {
		grant.manifest = "other"
	}
	install := func() error {
		entered++
		if mode == "sql-failure" {
			return errors.New("rolled back")
		}
		return nil
	}
	err := grant.apply(ctx, session, install)
	if (err == nil) != (mode == "active" || mode == "copied-grant") {
		t.Fatalf("result: %v", err)
	}
	if duplicate.apply(t.Context(), session, install) == nil || entered > 1 || authorized > 1 {
		t.Fatal("reused fresh permission")
	}
	if (mode == "installer-lost" || mode == "expired" || mode == "different-session" || mode == "different-manifest") && entered != 0 {
		t.Fatal("writer entered without exact grant")
	}
}

func TestN1StoreLeaseRechecksAfterLock(t *testing.T) {
	c, inv := n1VerifiedInput(t)
	fs := n1TestDirs(t)
	live := func() bool { return true }
	if err := fs.createPermit(c.Anchor.Root, inv); err != nil {
		t.Fatal(err)
	}
	if err := fs.saveCandidate(c, inv, live); err != nil {
		t.Fatal(err)
	}
	if err := fs.commit(t.Context(), c.Consent.Challenge, inv, live); err != nil {
		t.Fatal(err)
	}
	held := false
	session := &N1Stores{files: fs, candidate: c, inventory: inv, live: live, lock: func(ctx context.Context) (func(), error) {
		held = true
		if err := os.WriteFile(filepath.Join(fs.authority, "revoked"), nil, 0444); err != nil {
			t.Fatal(err)
		}
		return func() { held = false }, nil
	}}
	if release, err := session.Acquire(t.Context()); err == nil || release != nil || held {
		t.Fatal("accepted authority lost during acquisition or leaked lock")
	}
}
