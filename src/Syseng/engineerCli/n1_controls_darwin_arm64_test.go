//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func TestN1ModalControls(t *testing.T) {
	for _, key := range []uint16{36, 76, 53} {
		if !cancelKey(key) {
			t.Errorf("unsafe default key %d", key)
		}
	}
	for _, response := range []int{-1001, -1000, 0, 1, 1000, 1002} {
		if stageSelected(response) {
			t.Fatal("accepted a non-stage response")
		}
	}
	if !stageSelected(1001) {
		t.Fatal("stage unavailable")
	}
}

func TestN1PrivateChannelFailure(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires the approved private N1 patch")
	}
	patch, err := os.ReadFile(filepath.Join(dir, "N1.patch"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"refused", "late", "expired", "missing", "zero"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			s := n1Enrollment{challenge: [32]byte{77}, current: func() bool { return true }}
			if mode == "zero" {
				s.challenge = [32]byte{}
			}
			sent := false
			s.deliver = func(key ed25519.PublicKey, sig []byte) error {
				sent = true
				msg, err := broker.N1PolicyMessage(s.challenge, key)
				if err != nil || !ed25519.Verify(key, msg, sig) {
					t.Fatal("not the exact canonical consent")
				}
				if mode == "late" {
					cancel()
					return nil
				}
				return errors.New("not delivered")
			}
			if mode == "missing" {
				s.deliver = nil
			}
			if mode == "expired" {
				expired, stop := context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer stop()
				ctx = expired
			}
			err := s.confirm(ctx, patch, func(context.Context, []byte) bool { return true })
			if err == nil || sent != (mode == "late" || mode == "refused") {
				t.Fatalf("sent=%v err=%v", sent, err)
			}
		})
	}
}
