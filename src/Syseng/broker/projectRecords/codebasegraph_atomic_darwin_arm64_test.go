//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"database/sql"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
	"path/filepath"
	"testing"
)

func n1VerifiedInput(t *testing.T) (N1Candidate, []byte) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires reviewed N1 inventory")
	}
	inventory, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	w, c, p := signedPilotFixture(t)
	return N1Candidate{Consent: c, Anchor: w.Anchor, Package: p}, inventory
}

func TestN1BrokerVerifiesSuppliedCandidate(t *testing.T) {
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
	// The broker cannot read the controller's private files.
	fs.controller = filepath.Join(t.TempDir(), "not-visible")
	if fs.verifySupplied(c, inv) != nil {
		t.Fatal("verification depended on the private issuer directory")
	}
	altered := c
	altered.Package = bytes.Clone(c.Package)
	altered.Package[3] ^= 1
	if fs.verifySupplied(altered, inv) == nil {
		t.Fatal("changed envelope accepted")
	}
	if err := os.WriteFile(filepath.Join(fs.authority, "revoked"), nil, 0444); err != nil {
		t.Fatal(err)
	}
	if fs.verifySupplied(c, inv) == nil {
		t.Fatal("retained candidate revived revoked authority")
	}
}

func TestN1AtomicFirstRows(t *testing.T) {
	for _, mode := range []string{"active", "bad-policy", "revoked", "collision"} {
		t.Run(mode, func(t *testing.T) { n1AtomicCase(t, mode) })
	}
}

func n1AtomicCase(t *testing.T, mode string) {
	ctx := t.Context()
	candidate, inv := n1VerifiedInput(t)
	spec := pilotTestPaths(testPilotRoot)
	spec.Caller.PrincipalId = "codex"
	spec.Caller.Role = api.CallerRoleAgent
	spec.State.PolicyRevision = "p1"
	spec.State.ProofID = "initial"
	spec.State.ProofRevision = "first"
	spec.Roles[0].Public = []byte("dispatch")
	spec.Roles[1].Public = []byte("observe")
	spec.State.Version = "empty"
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, name := range []string{"controller", "reservation", "n1_head"} {
		if _, err := conn.ExecContext(ctx, "ATTACH DATABASE ? AS "+name, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if mode == "bad-policy" {
		candidate.Package[1] ^= 1
	}
	if mode == "collision" {
		if _, err := conn.ExecContext(ctx, "CREATE TABLE controller.activation(prior TEXT)"); err != nil {
			t.Fatal(err)
		}
	}
	current := func(context.Context) error {
		if mode == "revoked" {
			return errInstallation
		}
		return nil
	}
	err = installN1Rows(ctx, conn, spec, candidate, inv, current)
	if mode == "active" {
		if err != nil {
			t.Fatal(err)
		}
		got, err := draftRuleState(ctx, conn, spec.Caller.ProjectId)
		if err != nil || !bytes.Equal(got, candidate.Package) {
			t.Fatal("wrong retained policy")
		}
		for _, table := range []string{"controller.activation", "reservation.first_needs"} {
			var count int
			if err := conn.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 1 {
				t.Fatal(table, err)
			}
		}
		return
	}
	if err == nil {
		t.Fatal("invalid install committed")
	}
	for _, name := range []string{"main", "reservation", "controller"} {
		var n int
		if err := conn.QueryRowContext(ctx, "SELECT count(*) FROM "+name+".sqlite_master WHERE type='table'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		want := 0
		if name == "controller" && mode == "collision" {
			want = 1
		}
		if n != want {
			t.Errorf("%s has %d tables after denial", name, n)
		}
	}
}
