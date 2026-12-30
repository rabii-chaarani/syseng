//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func testStoreSession(t *testing.T) (*N1Stores, *n1Creation) {
	t.Helper()
	c, inv, installer := n1VerifiedInstallerInput(t)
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
	root := t.TempDir()
	spec := pilotTestPaths(root)
	for _, path := range []string{spec.Records, spec.Journal, spec.Control} {
		if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
	}
	spec.Installation = "generation"
	spec.Caller.PrincipalId = "codex"
	spec.Caller.Role = api.CallerRoleAgent
	spec.Profile = "syseng-codebasegraph"
	spec.EntrySHA256 = n1EntryDigest
	spec.State.Version = "fresh"
	spec.State.ProofID = "first"
	spec.State.ProofRevision = "generation"
	spec.State.PolicyRevision = "p1"
	for i, channel := range []bc.UC01ManagedChannel{bc.UC01ManagedChannelAgentDispatch, bc.UC01ManagedChannelHostObservation} {
		public, _, _ := ed25519.GenerateKey(nil)
		spec.Roles[i] = first.Role{Channel: channel, Public: public, PID: int64(i + 2)}
	}
	launch := N1Launch{Spec: spec, Signature: ed25519.Sign(installer, spec.Bytes())}
	s := &N1Stores{fresh: new(atomic.Bool), launch: launch, spec: spec, files: fs, candidate: c, inventory: inv, live: live, lock: func(context.Context) (func(), error) { return func() {}, nil }}
	grant := &n1Creation{used: new(atomic.Bool), session: s, manifest: n1Manifest(spec), consume: func(context.Context) error { return nil }}
	return s, grant
}

func TestN1CreateAndReopen(t *testing.T) {
	for _, mode := range []string{"current", "no-grant", "lost", "missing", "revoked", "changed-rule", "changed-directory", "reused", "overwritten", "unspent"} {
		t.Run(mode, func(t *testing.T) {
			s, g := testStoreSession(t)
			ctx := t.Context()
			if mode == "no-grant" {
				g = nil
			}
			if mode == "lost" {
				g.consume = func(context.Context) error { return errInstallation }
			}
			if mode == "overwritten" {
				if err := os.WriteFile(s.spec.Journal, []byte("do not overwrite"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			err := s.create(ctx, g)
			if mode == "no-grant" || mode == "lost" || mode == "overwritten" {
				if err == nil {
					t.Fatal("created unauthorized stores")
				}
				if _, e := os.Lstat(s.spec.Records); !os.IsNotExist(e) {
					t.Fatal("created partial Records")
				}
				if mode == "overwritten" {
					if got, _ := os.ReadFile(s.spec.Journal); string(got) != "do not overwrite" {
						t.Fatal("damaged original")
					}
				}
				return
			}
			if err != nil {
				t.Fatal("fresh installation", err)
			}
			if mode == "reused" && s.create(ctx, g) == nil {
				t.Fatal("second grant")
			}
			if mode == "unspent" {
				if db, err := s.open(ctx, true); err == nil {
					db.Close()
					t.Fatal("reopened unspent")
				}
				return
			}
			switch mode {
			case "missing":
				err = os.Remove(s.spec.Journal)
			case "revoked":
				err = s.files.revoke(ctx)
			case "changed-rule":
				db, e := sql.Open("sqlite", s.spec.Records)
				if e != nil {
					t.Fatal(e)
				}
				_, err = db.Exec("UPDATE project_records SET payload='changed' WHERE record_type=?", draftRuleAuthority)
				db.Close()
			case "changed-directory":
				err = os.Chmod(filepath.Dir(s.spec.Records), 0755)
			}
			if err != nil {
				t.Fatal(err)
			}
			db, err := s.open(ctx, false)
			if mode == "current" || mode == "reused" {
				if err != nil {
					t.Fatal("opening initial state", err)
				}
				defer db.Close()
				raw, err := draftRuleState(ctx, db.policy.db, s.spec.Caller.ProjectId)
				if err != nil || !bytes.Equal(raw, s.candidate.Package) {
					t.Fatal("wrong active package")
				}
			} else if err == nil {
				db.Close()
				t.Fatal("accepted stale or missing inputs")
			}
		})
	}
}

func TestN1FreshOpenOnce(t *testing.T) {
	s, grant := testStoreSession(t)
	ctx := t.Context()
	if err := s.create(ctx, grant); err != nil {
		t.Fatal(err)
	}
	copied := *s
	db, err := s.open(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if again, err := copied.open(ctx, false); err == nil {
		again.Close()
		t.Fatal("a copied session reused initial open permission")
	}
}
