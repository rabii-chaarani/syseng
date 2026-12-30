//go:build syseng_codebasegraph && syseng_enrollment_fixture && cgo

package broker

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

func TestN1ControllerExchange(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Fatal("private fixture location required")
	}
	inv, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"current", "wrong-proof", "revoked", "changed-peer", "late-revocation", "publication-lost", "readback-lost"} {
		t.Run(mode, func(t *testing.T) {
			runN1Exchange(t, inv, mode)
		})
	}
}

func runN1Exchange(t *testing.T, inv []byte, mode string) {
	client, server := n1SocketPair(t)
	var revoked, replaced atomic.Bool
	server.current = func() bool { return !replaced.Load() }
	permit := pr.FixtureN1Commission(inv, func() bool { return !revoked.Load() })
	var receipt [32]byte
	calls := 0
	ctl := n1Controller{permit: permit}
	ctl.publish = func(ctx context.Context, c pr.N1Candidate, live func() bool) error {
		calls++
		if mode == "late-revocation" {
			revoked.Store(true)
		}
		if !live() || c.Consent.VerifyPackage(c.Anchor, c.Package, inv) != nil {
			return errors.New("bad candidate")
		}
		if mode == "publication-lost" {
			return errors.New("not committed")
		}
		data, err := hex.DecodeString(c.Anchor.TransitionDigest)
		if err != nil {
			return err
		}
		copy(receipt[:], data)
		return nil
	}
	ctl.read = func(context.Context) ([32]byte, error) {
		if mode == "readback-lost" {
			return [32]byte{}, nil
		}
		return receipt, nil
	}
	done := make(chan error, 1)
	go func() { defer server.conn.Close(); done <- ctl.handle(server) }()
	got, err := client.authorize(func(ctx context.Context, ch [32]byte, live func() bool) (ed25519.PublicKey, []byte, error) {
		key, private, _ := ed25519.GenerateKey(nil)
		if mode == "wrong-proof" {
			ch[0] ^= 1
		}
		if mode == "revoked" {
			revoked.Store(true)
		}
		if mode == "changed-peer" {
			replaced.Store(true)
		}
		m, e := N1PolicyMessage(ch, key)
		if e != nil {
			return nil, nil, e
		}
		return key, ed25519.Sign(private, m), nil
	})
	serverErr := <-done
	expected := mode == "current"
	if (err == nil) != expected || expected && (got != receipt || serverErr != nil) || !expected && got != [32]byte{} {
		t.Fatalf("result %v server %v", err, serverErr)
	}
	wantPublish := expected || mode == "late-revocation" || mode == "publication-lost" || mode == "readback-lost"
	if (calls == 1) != wantPublish || calls > 1 {
		t.Fatal("unexpected publication count", calls)
	}
	revoked.Store(false)
	replaced.Store(false)
	if _, err := permit.Begin(t.Context(), func() bool { return true }); err == nil {
		t.Fatal("reissued after completed or lost exchange")
	}
	if mode == "readback-lost" {
		ctl.read = func(context.Context) ([32]byte, error) { return receipt, nil }
		next, peer := n1SocketPair(t)
		go func() { defer peer.conn.Close(); done <- ctl.handle(peer) }()
		again, readErr := next.status()
		if readErr != nil || <-done != nil || again != receipt || calls != 1 {
			t.Fatal("readback did not preserve the single commit")
		}
	}
}

func TestN1WithdrawnBeforeChallenge(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	inv, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	client, server := n1SocketPair(t)
	var revoked atomic.Bool
	permit := pr.FixtureN1Commission(inv, func() bool { return !revoked.Load() })
	p, err := permit.Begin(server.ctx, server.idle)
	if err != nil {
		t.Fatal(err)
	}
	revoked.Store(true)
	done := make(chan error, 1)
	go func() { defer server.conn.Close(); done <- new(n1Controller).enroll(server, p) }()
	_, _, err = client.receive()
	client.conn.Close()
	if err == nil || <-done == nil {
		t.Fatal("sent a challenge after the installer withdrew")
	}
}
