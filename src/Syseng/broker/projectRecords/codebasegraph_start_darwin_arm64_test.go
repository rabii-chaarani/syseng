//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type n1ProbeKey struct{ key ed25519.PrivateKey }

func (p n1ProbeKey) Close() {}

func (p n1ProbeKey) Respond(_ context.Context, q first.Challenge) ([]byte, error) {
	if q.Request.Purpose != "renew" {
		return nil, errInstallation
	}
	return ed25519.Sign(p.key, q.Bytes()), nil
}
func (p n1ProbeKey) Observe(_ context.Context, r first.Role, _ first.Request) (bc.UC01ManagedMessageEvidence, error) {
	var m bc.UC01ManagedMessageEvidence
	m.Enrollment.Channel = r.Channel
	m.Enrollment.PeerProcessId = r.PID
	m.Enrollment.ConnectionIdentity = first.Digest(r.Public)
	return m, nil
}

func TestN1StartRequiresLiveRenewal(t *testing.T) {
	for _, mode := range []string{"current", "wrong-receipt", "empty", "other-roles", "wrong-signer", "peer-loss", "nonclosing", "different-launch"} {
		t.Run(mode, func(t *testing.T) { testN1Renew(t, mode) })
	}
}

func testN1Renew(t *testing.T, mode string) {
	ctx := t.Context()
	root, issuer, _ := ed25519.GenerateKey(nil)
	prior := pilotTestPaths(testPilotRoot)
	prior.Caller.PrincipalId = "codex"
	prior.Caller.Role = api.CallerRoleAgent
	prior.EntrySHA256 = n1EntryDigest
	prior.Installation = "generation"
	prior.Profile = "syseng-codebasegraph"
	prior.State.Version, prior.State.ProofID, prior.State.ProofRevision, prior.State.PolicyRevision = "empty", "proof", "revision", "p1"
	next := prior
	var peers [2]first.Peer
	for i, ch := range []bc.UC01ManagedChannel{bc.UC01ManagedChannelAgentDispatch, bc.UC01ManagedChannelHostObservation} {
		old, _, _ := ed25519.GenerateKey(nil)
		pub, key, _ := ed25519.GenerateKey(nil)
		prior.Roles[i] = first.Role{PID: int64(i + 2), Channel: ch, Public: old}
		next.Roles[i] = first.Role{PID: int64(i + 4), Channel: ch, Public: pub}
		peers[i] = n1ProbeKey{key}
	}
	dir := t.TempDir()
	open := func(name string) *sql.DB {
		db, e := sql.Open("sqlite", filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	o := &N1Opened{control: open("control"), journal: open("journal")}
	a := api.AgentAttempt{Caller: prior.Caller, RequestFingerprint: new(string)}
	raw, err := json.Marshal(firstTestCreation(prior.State, a).Admission.Key)
	if err != nil {
		t.Fatal(err)
	}
	receipt := first.Digest(raw)
	exec := func(db *sql.DB, stmt string, values ...any) {
		if _, e := db.Exec(stmt, values...); e != nil {
			t.Fatal(e)
		}
	}
	exec(o.control, "CREATE TABLE activation(project,manifest,spent,receipt,revoked)")
	exec(o.control, "INSERT INTO activation VALUES('codebaseGraph',?,'effect',?,0)", n1Manifest(prior), receipt)
	exec(o.control, "CREATE TABLE observed(id TEXT PRIMARY KEY)")
	exec(o.control, "INSERT INTO observed VALUES(?),(?),(?)", "installer:"+first.Digest(root), "role:"+first.Digest(prior.Roles[0].Public), "role:"+first.Digest(prior.Roles[1].Public))
	exec(o.journal, "CREATE TABLE first_needs(project,proof,generation,retained)")
	exec(o.journal, "INSERT INTO first_needs VALUES('codebaseGraph','proof','revision',?)", raw)
	r := first.Renewal{Prior: prior, Next: next.Frozen(), Receipt: receipt}
	switch mode {
	case "empty":
		r.Receipt = ""
	case "wrong-receipt":
		r.Receipt = "other"
	case "wrong-signer":
		_, issuer, _ = ed25519.GenerateKey(nil)
	case "nonclosing":
		peers[1] = struct{ first.Endpoint }{peers[1].(first.Endpoint)}
	case "peer-loss":
		peers[0] = nil
	case "other-roles":
		peers[0], peers[1] = peers[1], peers[0]
	case "different-launch":
		next.Roles[0].PID++
	}
	r.Signature = ed25519.Sign(issuer, r.Next.Bytes())
	r.Permit = ed25519.Sign(issuer, r.Bytes())
	live := true
	guard := func(context.Context) (func(), error) {
		if !live {
			return nil, errInstallation
		}
		return func() {}, nil
	}
	err = o.startController(ctx, next, root, peers, &r, guard)
	if (err == nil) != (mode == "current") {
		t.Fatalf("renewal: %v", err)
	}
	expected := prior
	if mode == "current" {
		expected = next
		live = false
		if o.Controller.WithActive(ctx, func() error { return nil }) == nil {
			t.Fatal("lost authority after startup")
		}
	}
	var manifest, got string
	if err = o.control.QueryRow("SELECT manifest,receipt FROM activation").Scan(&manifest, &got); err != nil || manifest != n1Manifest(expected) || got != receipt {
		t.Fatal("unexpected activation", err)
	}
}
