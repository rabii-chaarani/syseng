//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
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
	for _, mode := range []string{"current", "wrong-receipt", "empty", "other-roles", "wrong-signer", "peer-loss", "nonclosing", "different-launch", "missing-schema", "missing-prior", "wrong-prior-bytes", "wrong-prior-signature", "revoked", "interrupted-swap", "older-prior", "interrupted-witness"} {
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
	o.control.SetMaxOpenConns(1)
	exec(o.control, "ATTACH DATABASE ? AS reservation", filepath.Join(dir, "journal"))
	exec(o.journal, "CREATE TABLE n1_latest(project TEXT PRIMARY KEY,manifest TEXT NOT NULL)")
	witness := n1Manifest(prior)
	if mode == "older-prior" {
		newer := prior.Frozen()
		newer.Roles[0].PID += 10
		witness = n1Manifest(newer)
	}
	exec(o.journal, "INSERT INTO n1_latest VALUES('codebaseGraph',?)", witness)
	if mode == "interrupted-witness" {
		exec(o.journal, "CREATE TRIGGER deny_witness_swap BEFORE UPDATE ON n1_latest BEGIN SELECT RAISE(ABORT,'interrupted witness'); END")
	}
	exec(o.control, "CREATE TABLE activation(project,manifest,spent,receipt,revoked)")
	exec(o.control, "INSERT INTO activation VALUES('codebaseGraph',?,'effect',?,0)", n1Manifest(prior), receipt)
	if mode != "missing-schema" {
		exec(o.control, "CREATE TABLE n1_activation_manifest(project TEXT PRIMARY KEY,spec BLOB NOT NULL,signature BLOB NOT NULL)")
	}
	priorBytes := prior.Bytes()
	priorSignature := ed25519.Sign(issuer, priorBytes)
	retainedPrior := bytes.Clone(priorBytes)
	retainedSignature := bytes.Clone(priorSignature)
	switch mode {
	case "wrong-prior-bytes":
		retainedPrior[len(retainedPrior)-1] ^= 1
	case "wrong-prior-signature":
		retainedSignature[0] ^= 1
	}
	if mode != "missing-prior" && mode != "missing-schema" {
		exec(o.control, "INSERT INTO n1_activation_manifest VALUES('codebaseGraph',?,?)", retainedPrior, retainedSignature)
	}
	if mode == "revoked" {
		exec(o.control, "UPDATE activation SET revoked=1")
	}
	if mode == "interrupted-swap" {
		exec(o.control, "CREATE TRIGGER deny_manifest_swap BEFORE UPDATE ON n1_activation_manifest BEGIN SELECT RAISE(ABORT,'interrupted swap'); END")
	}
	initialPrior := bytes.Clone(retainedPrior)
	initialSignature := bytes.Clone(retainedSignature)
	exec(o.control, "CREATE TABLE observed(id TEXT PRIMARY KEY)")
	exec(o.control, "INSERT INTO observed VALUES(?),(?),(?)", "installer:"+first.Digest(root), "role:"+first.Digest(prior.Roles[0].Public), "role:"+first.Digest(prior.Roles[1].Public))
	exec(o.journal, "CREATE TABLE first_needs(project,proof,generation,retained)")
	exec(o.journal, "INSERT INTO first_needs VALUES('codebaseGraph','proof','revision',?)", raw)
	if mode == "current" || mode == "older-prior" {
		m, e := readN1Prior(ctx, filepath.Join(dir, "control"), filepath.Join(dir, "journal"), root)
		if mode == "current" && (e != nil || m.Manifest != witness || m.Receipt != receipt) || mode == "older-prior" && e == nil {
			t.Fatal("prior read", e)
		}
	}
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
	expectedBytes := initialPrior
	expectedSignature := initialSignature
	if mode == "current" {
		expected = next
		witness = n1Manifest(next)
		expectedBytes = next.Bytes()
		expectedSignature = r.Signature
		live = false
		if o.Controller.WithActive(ctx, func() error { return nil }) == nil {
			t.Fatal("lost authority after startup")
		}
	}
	var manifest, got string
	if err = o.journal.QueryRow("SELECT manifest FROM n1_latest WHERE project='codebaseGraph'").Scan(&got); err != nil || got != witness {
		t.Fatal("unexpected journal witness", err)
	}
	if err = o.control.QueryRow("SELECT manifest,receipt FROM activation").Scan(&manifest, &got); err != nil || manifest != n1Manifest(expected) || got != receipt {
		t.Fatal("unexpected activation", err)
	}
	if mode == "missing-prior" || mode == "missing-schema" {
		err = o.control.QueryRow("SELECT spec,signature FROM n1_activation_manifest WHERE project='codebaseGraph'").Scan(&retainedPrior, &retainedSignature)
		if mode == "missing-prior" && err != sql.ErrNoRows {
			t.Fatal("missing prior metadata was repaired or accepted", err)
		}
		if mode == "missing-schema" && err == nil {
			t.Fatal("missing metadata schema was repaired or accepted")
		}
		return
	}
	if err = o.control.QueryRow("SELECT spec,signature FROM n1_activation_manifest WHERE project='codebaseGraph'").Scan(&retainedPrior, &retainedSignature); err != nil ||
		!bytes.Equal(retainedPrior, expectedBytes) || !bytes.Equal(retainedSignature, expectedSignature) {
		t.Fatal("unexpected signed activation metadata", err)
	}
}
