//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
)

func TestN1NoControllerNoDialog(t *testing.T) {
	if requestN1Consent(t.Context(), nil) == nil {
		t.Fatal("missing deployment controller admitted")
	}
}

func TestN1ConsentBoundary(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires the approved private N1 patch")
	}
	patch, err := os.ReadFile(filepath.Join(dir, "N1.patch"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"cancel", "timeout", "lost", "changed", "stale", "confirmed"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			live := true
			presented, published := 0, 0
			session := &n1Enrollment{challenge: [32]byte{1}, current: func() bool { return live }}
			session.deliver = func(pub ed25519.PublicKey, sig []byte) error {
				published++
				if len(sig) != ed25519.SignatureSize || len(pub) != ed25519.PublicKeySize {
					t.Fatal("invalid detached proof")
				}
				return nil
			}
			input := bytes.Clone(patch)
			if mode == "changed" {
				input[0] ^= 1
			}
			if mode == "stale" {
				live = false
			}
			prompt := func(_ context.Context, b []byte) bool {
				presented++
				if !bytes.Equal(b, patch) {
					t.Fatal("different bytes displayed")
				}
				if mode == "lost" {
					live = false
				}
				if mode == "timeout" {
					cancel()
				}
				return mode != "cancel"
			}
			err := session.confirm(ctx, input, prompt)
			if (err == nil) != (mode == "confirmed") || (published == 1) != (mode == "confirmed") {
				t.Fatalf("mode %s published %d error %v", mode, published, err)
			}
			if (mode == "changed" || mode == "stale") && presented != 0 {
				t.Fatal("unsafe prompt")
			}
			live = true
			if session.confirm(ctx, patch, prompt) == nil || presented > 1 || published > 1 {
				t.Fatal("enrollment was reused")
			}
		})
	}
}
