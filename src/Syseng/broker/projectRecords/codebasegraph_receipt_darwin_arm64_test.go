//go:build syseng_codebasegraph && cgo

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

func TestN1ReceiptNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "receipt")
	if err := publishN1File(file, []byte("first"), 0444, func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	if publishN1File(file, []byte("other"), 0444, func() bool { return true }) == nil {
		t.Fatal("replaced existing receipt")
	}
	got, err := os.ReadFile(file)
	if err != nil || string(got) != "first" {
		t.Fatal("original publication lost", err)
	}
	other := filepath.Join(dir, "cancelled")
	if publishN1File(other, got, 0444, func() bool { return false }) == nil {
		t.Fatal("accepted cancellation")
	}
	if _, err = os.Lstat(other); !os.IsNotExist(err) {
		t.Fatal("cancelled publication visible")
	}
}

func TestN1ReceiptIndependentCurrentness(t *testing.T) {
	path := os.Getenv("SYSENG_TEST_N1_DIR")
	if path == "" {
		t.Skip("requires reviewed inventory")
	}
	inv, err := os.ReadFile(filepath.Join(path, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"current", "unsynced", "cancelled", "lost-peer", "wrong-challenge", "missing", "reboot", "revoked", "changed", "role-replaced", "substituted", "repeated"} {
		t.Run(mode, func(t *testing.T) { checkN1Receipt(t, mode, inv) })
	}
}

func checkN1Receipt(t *testing.T, mode string, inv []byte) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	key, sk, _ := ed25519.GenerateKey(nil)
	current := func() bool { return true }
	controller := N1Commission{root: key, signer: sk, inventory: inv, current: current, used: new(atomic.Bool)}
	pending, err := controller.Begin(ctx, current)
	if err != nil {
		t.Fatal(err)
	}
	pub, private, _ := ed25519.GenerateKey(nil)
	consent := CodebaseGraphConsent{Challenge: pending.Challenge(), EngineerKey: pub}
	msg, _ := consent.PolicyMessage()
	candidate, err := pending.Candidate(pub, ed25519.Sign(private, msg))
	if err != nil {
		t.Fatal(err)
	}
	fs := n1TestDirs(t)
	if err := fs.createPermit(key, inv); err != nil {
		t.Fatal(err)
	}
	if _, err = fs.readCurrent(inv); err == nil {
		t.Fatal("permit alone enabled the project")
	}
	if err = fs.saveCandidate(candidate, inv, current); err != nil {
		t.Fatal(err)
	}
	if _, err = fs.readCurrent(inv); err == nil {
		t.Fatal("private candidate independently activated itself")
	}
	challenge := consent.Challenge
	live := func() bool { return mode != "lost-peer" }
	if mode == "cancelled" {
		cancel()
	}
	if mode == "wrong-challenge" {
		challenge[0] ^= 1
	}
	if mode == "unsynced" {
		// Model a visible exclusive rename without confirmed post-rename sync.
		_, receipt, e := fs.readCandidate(inv)
		if e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(fs.authority, "current")
		if e = os.WriteFile(path, receipt, 0444); e != nil {
			t.Fatal(e)
		}
		if _, e = fs.readCurrent(inv); e == nil {
			t.Fatal("visible receipt treated as durable")
		}
		if fs.commit(ctx, challenge, inv, live) == nil {
			t.Fatal("uncertain commitment repeated")
		}
		return
	}
	err = fs.commit(ctx, challenge, inv, live)
	if mode == "cancelled" || mode == "lost-peer" || mode == "wrong-challenge" {
		if err == nil {
			t.Fatal("committed without a live installation")
		}
		if _, err = fs.readCurrent(inv); err == nil {
			t.Fatal("reported a cancelled receipt")
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	switch mode {
	case "missing":
		err = os.Remove(filepath.Join(fs.authority, "current"))
	case "reboot":
		fs.boot = func() (string, error) { return "new-boot", nil }
	case "revoked":
		err = os.WriteFile(filepath.Join(fs.authority, "revoked"), nil, 0444)
	case "changed":
		err = os.WriteFile(filepath.Join(fs.controller, "candidate"), []byte("{}"), 0600)
	case "role-replaced":
		fs.images = func() ([3]n1RoleFile, error) {
			return [3]n1RoleFile{{Hash: "installer"}, {Hash: "controller"}, {Hash: "other"}}, nil
		}
	case "substituted":
		err = os.Rename(fs.authority, fs.authority+"-replaced")
		if err == nil {
			err = os.Mkdir(fs.authority, 0755)
		}
	case "repeated":
		if fs.commit(ctx, challenge, inv, current) == nil {
			t.Fatal("second commitment")
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	active, err := fs.readCurrent(inv)
	if mode == "current" || mode == "repeated" {
		if err != nil || !bytes.Equal(active.Package, candidate.Package) {
			t.Fatal("failed independent receipt readback", err)
		}
	} else if err == nil {
		t.Fatal("restored or substituted state trusted")
	}
}

func TestN1RejectOversizeBeforeRead(t *testing.T) {
	fs := n1TestDirs(t)
	path := filepath.Join(fs.controller, "candidate")
	if err := os.WriteFile(path, []byte{}, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 587197+1); err != nil {
		t.Fatal(err)
	}
	if data, err := readN1File(path, fs.controllerID, fs.controllerGroup, 0600); err == nil || len(data) != 0 {
		t.Fatal("oversized input was read")
	}
}
