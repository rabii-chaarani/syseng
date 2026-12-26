//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"testing"
	"time"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func TestN1RestartOnly(t *testing.T) {
	for _, mode := range []string{"same", "other-receipt", "wrong-issuer", "other-broker", "mixed", "not-signed", "empty"} {
		t.Run(mode, func(t *testing.T) {
			root, sk, _ := ed25519.GenerateKey(nil)
			p := n1PermitRecord{Root: root, ID: "generation"}
			set := N1RoleSet{}
			for i, k := range []*N1RolePin{&set.Adapter, &set.Host, &set.Broker} {
				pub, _, _ := ed25519.GenerateKey(nil)
				k.PID = uint32(i + 10)
				k.Key = [32]byte(pub)
			}
			broker, key, _ := ed25519.GenerateKey(nil)
			set.Broker.Key = [32]byte(broker)
			receipt := first.Digest([]byte("root receipt"))
			observe := func(pid, uid, gid int) (first.PilotProcess, error) {
				return first.PilotProcess{PID: pid, UID: uid, GID: gid, Lifetime: 2}, nil
			}
			l, e := set.manifest(p, receipt, 31, observe)
			if e != nil {
				t.Fatal(e)
			}
			l.Restart = true
			l.Signature = ed25519.Sign(sk, l.Spec.Bytes())
			l.Proof = ed25519.Sign(sk, l.message(receipt))
			prior := l.Spec.Frozen()
			for i := range prior.Roles {
				pub, _, _ := ed25519.GenerateKey(nil)
				prior.Roles[i].Public = pub
				prior.Roles[i].PID += 5
			}
			meta, e := first.NewN1ActivationMetadata(prior, root, ed25519.Sign(sk, prior.Bytes()))
			if e != nil {
				t.Fatal(e)
			}
			meta.Receipt = first.Digest([]byte("original spent key"))
			meta.Spent = "first"
			if mode == "same" {
				for _, loss := range []bool{false, true} {
					testN1Relay(t, l, meta, key, append(ed25519.PrivateKey(nil), sk...), root, loss)
				}
			}
			if mode == "empty" {
				meta.Receipt = ""
			}
			if mode == "not-signed" {
				meta.Signature[0]++
			}
			req, e := n1ResumeRequest(l, meta, key)
			if mode == "empty" {
				if e == nil {
					t.Fatal("empty prior receipt accepted")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "other-receipt":
				req.Receipt[0]++
			case "wrong-issuer":
				_, sk, _ = ed25519.GenerateKey(nil)
			case "other-broker":
				l.Broker.PID++
			case "mixed":
				l.Engineer = [32]byte{1}
			}
			r, e := req.renewal(l, root)
			if mode == "same" {
				if e != nil {
					t.Fatal(e)
				}
				r.Permit = ed25519.Sign(sk, r.Bytes())
				if !r.Authorized(root) || r.Receipt != meta.Receipt || n1Manifest(r.Prior) != meta.Manifest {
					t.Fatal("invalid transition")
				}
			} else if e == nil {
				if mode != "wrong-issuer" {
					t.Fatal("wrong request accepted")
				}
				r.Permit = ed25519.Sign(sk, r.Bytes())
				if r.Authorized(root) {
					t.Fatal("wrong issuer")
				}
			}
		})
	}
}

func TestN1NoSetupFromRestart(t *testing.T) {
	s, g := testStoreSession(t)
	s.launch.Restart = true
	if s.create(t.Context(), g) == nil {
		t.Fatal("restart entered fresh setup")
	}
}

func TestN1RestartNeedsOriginalHandoff(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := ServeN1Renewal(ctx); err == nil {
		t.Fatal("ambient signer")
	}
}

func testN1Relay(t *testing.T, l N1Launch, m first.N1ActivationMetadata, key, issuer ed25519.PrivateKey, root ed25519.PublicKey, lose bool) {
	t.Helper()
	a, b := n1HandoffPair(t)
	c, d := n1HandoffPair(t)
	ctx := t.Context()
	live := func() bool { return true }
	broker, installer := n1Handoff{a, ctx, live}, n1Handoff{b, ctx, live}
	control, child := n1Handoff{c, ctx, live}, n1Handoff{d, ctx, live}
	signed, finished := make(chan error, 1), make(chan error, 1)
	go func() { defer d.Close(); signed <- child.signRenewal(l, root, issuer, live) }()
	go func() { defer c.Close(); finished <- installer.forwardRenewal(control, l, root) }()
	r, err := broker.requestRenewal(l, m, key, root)
	if err != nil || !r.Authorized(root) || r.Receipt != m.Receipt {
		t.Fatal("renewal relay", err)
	}
	select {
	case e := <-finished:
		t.Fatal("installer finished before readback", e)
	case e := <-signed:
		t.Fatal("issuer finished before readback", e)
	default:
	}
	if !broker.active() || !control.active() {
		t.Fatal("lost a participant before readback")
	}
	if lose {
		a.Close()
	} else if !broker.write(n1Verified, nil) {
		t.Fatal("readback lost")
	}
	if e := <-finished; (e != nil) != lose {
		t.Fatal("installer result", e)
	}
	if e := <-signed; (e != nil) != lose {
		t.Fatal("controller result", e)
	}
}
