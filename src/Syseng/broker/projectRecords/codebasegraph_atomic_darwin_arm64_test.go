//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
	"path/filepath"
	"testing"
)

func n1VerifiedInput(t *testing.T) (N1Candidate, []byte) {
	candidate, inventory, _ := n1VerifiedInstallerInput(t)
	return candidate, inventory
}

func n1VerifiedInstallerInput(t *testing.T) (N1Candidate, []byte, ed25519.PrivateKey) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires reviewed N1 inventory")
	}
	inventory, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	w, c, p, installer := signedPilotFixtureWithRoot(t)
	return N1Candidate{Consent: c, Anchor: w.Anchor, Package: p}, inventory, installer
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
	candidate, inv, installer := n1VerifiedInstallerInput(t)
	spec := pilotTestPaths(testPilotRoot)
	spec.Installation = "generation"
	spec.Caller.PrincipalId = "codex"
	spec.Caller.Role = api.CallerRoleAgent
	spec.Profile = "syseng-codebasegraph"
	spec.EntrySHA256 = n1EntryDigest
	spec.State.PolicyRevision = "p1"
	spec.State.ProofID = "initial"
	spec.State.ProofRevision = "first"
	spec.State.Version = "empty"
	for i, channel := range []bc.UC01ManagedChannel{bc.UC01ManagedChannelAgentDispatch, bc.UC01ManagedChannelHostObservation} {
		public, _, _ := ed25519.GenerateKey(nil)
		spec.Roles[i] = first.Role{Channel: channel, Public: public, PID: int64(i + 2)}
	}
	signature := ed25519.Sign(installer, spec.Bytes())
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
	err = installN1Rows(ctx, conn, spec, signature, candidate, inv, current)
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
		var retained, retainedSignature []byte
		if err := conn.QueryRowContext(ctx, "SELECT spec,signature FROM controller.n1_activation_manifest WHERE project=?", spec.Caller.ProjectId).Scan(&retained, &retainedSignature); err != nil ||
			!bytes.Equal(retained, spec.Bytes()) || !bytes.Equal(retainedSignature, signature) {
			t.Fatal("wrong signed activation metadata", err)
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
