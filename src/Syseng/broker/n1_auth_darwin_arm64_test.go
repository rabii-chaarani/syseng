//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"crypto/ed25519"
	"testing"
	"time"
)

func TestN1NoPrivateProofAfterDisconnect(t *testing.T) {
	client, server := n1SocketPair(t)
	called := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := client.authorize(func(ctx context.Context, c [32]byte, current func() bool) (ed25519.PublicKey, []byte, error) {
			if c[0] != 1 || !current() {
				t.Error("missing live challenge")
			}
			close(called)
			<-ctx.Done()
			return make([]byte, 32), make([]byte, 64), nil
		})
		done <- err
	}()
	if op, _, err := server.receive(); err != nil || op != n1Enroll {
		t.Fatal("missing enrollment request")
	}
	id := [32]byte{1}
	if server.send(n1Challenge, id[:]) != nil {
		t.Fatal("send failed")
	}
	select {
	case <-called:
	case <-client.ctx.Done():
		t.Fatal("no request")
	}
	server.conn.Close()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("late consent admitted")
		}
	case <-time.After(time.Second):
		t.Fatal("lost peer did not cancel prompt")
	}
}

func TestN1LateOrUnrequestedReceipt(t *testing.T) {
	for _, mode := range []string{"early", "lost", "zero", "wrong", "valid"} {
		t.Run(mode, func(t *testing.T) {
			client, server := n1SocketPair(t)
			received := false
			done := make(chan error, 1)
			go func() {
				_, err := client.authorize(func(ctx context.Context, c [32]byte, current func() bool) (ed25519.PublicKey, []byte, error) {
					received = true
					key, sk, _ := ed25519.GenerateKey(nil)
					m, e := N1PolicyMessage(c, key)
					if e != nil {
						return nil, nil, e
					}
					return key, ed25519.Sign(sk, m), nil
				})
				done <- err
			}()
			if kind, _, err := server.receive(); err != nil || kind != n1Enroll {
				t.Fatal("missing enrollment request")
			}
			id := [32]byte{1}
			if mode == "early" {
				server.send(n1Receipt, id[:])
			} else {
				if err := server.send(n1Challenge, id[:]); err != nil {
					t.Fatal(err)
				}
				kind, data, err := server.receive()
				if err != nil || kind != n1Proof || len(data) != n1ProofSize {
					t.Fatal("missing proof", err)
				}
				key := ed25519.PublicKey(data[:32])
				m, e := N1PolicyMessage(id, key)
				if e != nil || !ed25519.Verify(key, m, data[32:]) {
					t.Fatal("wrong proof")
				}
				switch mode {
				case "lost":
					server.conn.Close()
				case "zero":
					server.send(n1Receipt, make([]byte, 32))
				case "wrong":
					server.send(n1Challenge, id[:])
				case "valid":
					if server.send(n1Receipt, id[:]) != nil {
						t.Fatal("no receipt")
					}
					if kind, _, err := server.receive(); err != nil || kind != n1Received {
						t.Fatal("unconfirmed receipt")
					}
					server.conn.Close()
				}
			}
			if err := <-done; (err == nil) != (mode == "valid") || received != (mode != "early") {
				t.Fatalf("received=%v error=%v", received, err)
			}
		})
	}
}
