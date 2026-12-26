//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestN1SetupOneShot(t *testing.T) {
	for _, mode := range []string{"fresh", "wrong-key", "wrong-launch", "revoked", "disconnected", "expired", "admin-restart"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			s, _ := testStoreSession(t)
			pub, key, _ := ed25519.GenerateKey(nil)
			launch := N1Launch{Spec: s.spec, Signature: s.launch.Signature, BrokerKey: pub, Proof: make([]byte, 64)}
			s.launch = launch.frozen()
			grant := N1InstallGrant{used: new(atomic.Bool), current: func() bool { return mode != "revoked" }}
			if mode == "admin-restart" {
				grant = N1InstallGrant{}
			}
			copyOfGrant := grant
			if mode == "wrong-key" {
				_, key, _ = ed25519.GenerateKey(nil)
			}
			if mode == "wrong-launch" {
				launch.Proof[0]++
			}
			if mode == "expired" {
				cancel()
			}
			root, broker := n1HandoffPair(t)
			if mode == "disconnected" {
				broker.Close()
			}
			live := func() bool { return true }
			admin := n1Handoff{root, ctx, live}
			client := n1Handoff{broker, ctx, live}
			done := make(chan error, 1)
			go func() { defer root.Close(); done <- grant.offer(admin, launch) }()
			err := s.initialize(ctx, client, key)
			// A successful broker remains in service through installer verification.
			if err != nil {
				broker.Close()
			}
			adminErr := <-done
			broker.Close()
			if mode == "fresh" {
				if err != nil || adminErr != nil {
					t.Fatalf("live grant: %v / %v", err, adminErr)
				}
				o, e := s.open(ctx, false)
				if e != nil {
					t.Fatal(e)
				}
				o.Close()
			} else if err == nil || adminErr == nil || s.fresh.Load() {
				t.Fatalf("invalid launch authorized: %v / %v", err, adminErr)
			}
			if copyOfGrant.used != nil && !copyOfGrant.used.Load() {
				t.Fatal("setup permission survived attempt")
			}
		})
	}
}

func TestN1BrokerJobIdentity(t *testing.T) {
	const label = "local.syseng.codebasegraph.needs"
	const dir = "/private/var/db/syseng-codebasegraph-install"
	text := "system/" + label + " = {\n\tpath = " + dir + "/job.plist\n\tstate = running\n\tprogram = " + dir + "/bootstrap\n\tpid = 123\n\tendpoints = {\n"
	for _, name := range []string{".host", ".adapter"} {
		text += "\t\t\"" + label + name + "\" = {\n\t\t\tmanaged = 1\n\t\t}\n"
	}
	text += "\t}\n}\n"
	if !n1JobMatches(text, 123) {
		t.Fatal("exact job refused")
	}
	for _, bad := range []string{"system/", "job.plist", "running", "bootstrap", "pid = 123", ".adapter", ".host", "managed = 1", "endpoints = {"} {
		if n1JobMatches(strings.Replace(text, bad, "unrelated", 1), 123) {
			t.Fatal("stale job", bad)
		}
	}
	if n1JobMatches(strings.Replace(text, "pid = 123", "pid = 456\n\tpid = 123", 1), 123) || n1JobMatches(text, 12) {
		t.Fatal("ambiguous job")
	}
}

func TestN1UnknownSetupConfirmation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	s, _ := testStoreSession(t)
	pub, key, _ := ed25519.GenerateKey(nil)
	s.launch = N1Launch{Spec: s.spec, Signature: s.launch.Signature, BrokerKey: pub, Proof: make([]byte, 64)}
	root, broker := n1HandoffPair(t)
	live := func() bool { return true }
	admin := n1Handoff{root, ctx, live}
	client := n1Handoff{broker, ctx, live}
	done := make(chan bool, 1)
	go func() {
		defer root.Close()
		nonce := [32]byte{1}
		var proof [ed25519.SignatureSize]byte
		done <- admin.write(n1SetupChallenge, nonce[:]) && admin.expect(n1SetupProof, proof[:]) && admin.write(n1SetupAllowed, nonce[:]) && admin.expect(n1SetupCreated, nil)
	}()
	err := s.initialize(ctx, client, key)
	broker.Close()
	if !<-done {
		t.Fatal("did not reach final installer confirmation")
	}
	if err == nil || s.fresh.Load() {
		t.Fatal("opened before the installer confirmed setup")
	}
}

func TestN1InstallerWaitsForLaunchConfirmation(t *testing.T) {
	for _, mode := range []string{"received", "wrong", "dropped", "controller-lost"} {
		t.Run(mode, func(t *testing.T) {
			root, child := n1HandoffPair(t)
			live := func() bool { return true }
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			admin := n1Handoff{root, ctx, live}
			controller := n1Handoff{child, ctx, live}
			done := make(chan error, 1)
			go func() {
				defer child.Close()
				if mode == "dropped" {
					done <- nil
					return
				}
				if mode == "wrong" {
					controller.expect(n1LaunchComplete, nil)
					controller.write(n1LaunchRequest, nil)
					done <- nil
					return
				}
				if mode == "controller-lost" {
					controller.present = func() bool { return false }
				}
				done <- controller.confirmLaunchComplete()
			}()
			err := admin.finishLaunch()
			root.Close()
			remote := <-done
			if mode == "received" {
				if err != nil || remote != nil {
					t.Fatalf("failed to finish live handoff %v %v", err, remote)
				}
			} else if err == nil {
				t.Fatal("installer mistook write completion for controller receipt")
			}
		})
	}
}
