//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"testing"
	"time"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func TestN1LaunchConfirmation(t *testing.T) {
	for _, mode := range []string{"current", "substitution", "wrong-issuer", "swapped-key", "duplicate-process", "receipt", "lost-installer", "no-engineer"} {
		t.Run(mode, func(t *testing.T) { confirmN1Fixture(t, mode) })
	}
}

func confirmN1Fixture(t *testing.T, mode string) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	pub, issuer, _ := ed25519.GenerateKey(nil)
	p := n1PermitRecord{ID: "trusted", Root: pub}
	var pins N1RoleSet
	for i, role := range []*N1RolePin{&pins.Broker, &pins.Adapter, &pins.Host} {
		key, _, _ := ed25519.GenerateKey(nil)
		role.PID = uint32(101 + i)
		role.Key = [32]byte(key)
	}
	if mode == "swapped-key" {
		pins.Adapter.Key = pins.Host.Key
	}
	if mode == "duplicate-process" {
		pins.Broker.PID = pins.Host.PID
	}
	if mode == "wrong-issuer" {
		_, issuer, _ = ed25519.GenerateKey(nil)
	}
	observe := func(pid, uid, gid int) (first.PilotProcess, error) {
		return first.PilotProcess{PID: pid, UID: uid, GID: gid, Lifetime: 123}, nil
	}
	receipt := first.Digest([]byte("test"))
	launch, err := pins.manifest(p, receipt, 100, observe)
	if mode == "swapped-key" || mode == "duplicate-process" {
		if err == nil {
			t.Fatal("accepted duplicate roles")
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	original := launch.frozen()
	if mode != "no-engineer" {
		original.Engineer = [32]byte{9}
	}
	root, controller := n1HandoffPair(t)
	installer := n1Handoff{root, ctx, func() bool { return true }}
	child := n1Handoff{controller, ctx, func() bool { return mode != "lost-installer" }}
	done := make(chan error, 1)
	go func() {
		defer controller.Close()
		done <- child.confirmRoles(issuer, receipt, func(request N1RoleSet) (N1Launch, error) {
			if request != pins {
				return N1Launch{}, errInstallation
			}
			return original, nil
		})
	}()
	if mode == "substitution" {
		launch.Host.Lifetime++
	}
	expected := receipt
	if mode == "receipt" {
		expected = first.Digest([]byte("other"))
	}
	err = installer.requestRoles(pins, &launch, p, expected)
	root.Close()
	reported := <-done
	if mode == "current" {
		if launch.Engineer != original.Engineer || err != nil || reported != nil || !launch.signed(p, receipt) || !registeredPilotStores(461, 461, launch.Spec) || launch.Spec.Caller.PrincipalId != "codex" {
			t.Fatalf("current handoff failed %v / %v", err, reported)
		}
		launch.Engineer[7]++
		if launch.signed(p, receipt) {
			t.Fatal("substituted engineer generation")
		}
	} else if err == nil {
		t.Fatal("accepted other launch")
	}
}
