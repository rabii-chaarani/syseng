//go:build syseng_codebasegraph

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestN1NoIndependentPermit(t *testing.T) {
	empty := new(N1Commission)
	if _, err := empty.Begin(t.Context(), func() bool { return true }); err == nil {
		t.Fatal("empty installation issued challenge")
	}
}

func TestN1OneUseCandidate(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires reviewed inventory")
	}
	inv, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"ok", "revoked", "lost", "cancel", "altered", "wrong key", "different challenge", "wrong inventory", "wrong root", "same key"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			live, valid := true, true
			root, sk, _ := ed25519.GenerateKey(nil)
			issuer := &N1Commission{used: new(atomic.Bool), root: root, signer: sk, inventory: bytes.Clone(inv), current: func() bool { return valid }}
			if mode == "wrong inventory" {
				issuer.inventory[0] ^= 1
			}
			if mode == "wrong root" {
				issuer.root, _, _ = ed25519.GenerateKey(nil)
			}
			copyIssuer := *issuer
			pending, err := issuer.Begin(ctx, func() bool { return live })
			if mode == "wrong inventory" || mode == "wrong root" {
				if err == nil {
					t.Fatal("invalid permit issued challenge")
				}
				return
			}
			if err != nil || pending.Challenge() == [32]byte{} {
				t.Fatal("no challenge", err)
			}
			if _, err := copyIssuer.Begin(ctx, func() bool { return true }); err == nil {
				t.Fatal("installer permit reused")
			}
			pub, key, _ := ed25519.GenerateKey(nil)
			if mode == "same key" {
				pub, key = root, sk
			}
			consent := CodebaseGraphConsent{Challenge: pending.Challenge(), EngineerKey: pub}
			if mode == "different challenge" {
				consent.Challenge[0] ^= 1
			}
			msg, err := consent.PolicyMessage()
			if err != nil {
				t.Fatal(err)
			}
			sig := ed25519.Sign(key, msg)
			switch mode {
			case "revoked":
				valid = false
			case "lost":
				live = false
			case "cancel":
				cancel()
			case "altered":
				sig[0] ^= 1
			case "wrong key":
				pub, _, _ = ed25519.GenerateKey(nil)
			}
			copyPending := *pending
			candidate, err := pending.Candidate(pub, sig)
			if mode == "ok" {
				if err != nil || !bytes.Equal(root, candidate.Anchor.Root) || candidate.Anchor.Generation != 1 || consent.VerifyPackage(candidate.Anchor, candidate.Package, inv) != nil {
					t.Fatal("canonical policy package rejected", err)
				}
			} else if err == nil || len(candidate.Package) != 0 {
				t.Fatal("invalid proof issued a candidate")
			}
			live, valid = true, true
			if _, err := copyPending.Candidate(pub, sig); err == nil {
				t.Fatal("challenge reused")
			}
		})
	}
}
