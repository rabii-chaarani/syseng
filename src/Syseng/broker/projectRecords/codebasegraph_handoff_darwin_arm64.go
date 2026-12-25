//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

const (
	n1RootKey byte = iota + 1
	n1PermitPin
	n1Nonce
	n1ConsentReady
	n1CandidateReady
	n1CheckPeer
	n1CommitReady
	n1Committed
)

// Each end is inherited by exactly one launch. There are no reconnects or
// caller-selected commands. Only the public key and metadata cross this pipe.
type n1Handoff struct {
	conn    *net.UnixConn
	ctx     context.Context
	present func() bool
}

func (h n1Handoff) active() bool {
	if h.ctx.Err() != nil || !h.present() {
		return false
	}
	raw, err := h.conn.SyscallConn()
	if err != nil {
		return false
	}
	live := false
	err = raw.Control(func(fd uintptr) {
		p := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		_, e := unix.Poll(p, 0)
		live = e == nil && p[0].Revents&(unix.POLLERR|unix.POLLHUP|unix.POLLNVAL) == 0
	})
	return err == nil && live && h.ctx.Err() == nil
}

func (h n1Handoff) write(kind byte, data []byte) bool {
	if !h.active() {
		return false
	}
	buf := append([]byte{kind}, data...)
	n, err := h.conn.Write(buf)
	return err == nil && n == len(buf)
}

func (h n1Handoff) expect(kind byte, data []byte) bool {
	if !h.active() {
		return false
	}
	var tag [1]byte
	if _, err := io.ReadFull(h.conn, tag[:]); err != nil || tag[0] != kind {
		return false
	}
	_, err := io.ReadFull(h.conn, data)
	return err == nil && h.ctx.Err() == nil && h.present()
}

type n1LiveCommission struct {
	n1Handoff
	files                             n1AuthorityFiles
	nonce                             [32]byte
	publishOnce, published, confirmed atomic.Bool
	key                               ed25519.PrivateKey
}

// An installer connection alone cannot reestablish lost or partial state.
func (fs n1AuthorityFiles) unused() bool {
	if _, err := fs.ready(); err != nil {
		return false
	}
	for _, path := range []string{filepath.Join(fs.authority, "synced"), filepath.Join(fs.authority, "current"), filepath.Join(fs.authority, "permit"),
		filepath.Join(fs.install, "registration"), filepath.Join(fs.controller, "issuer"), filepath.Join(fs.controller, "candidate")} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return false
		}
	}
	return true
}

func (fs n1AuthorityFiles) commission(ctx context.Context, conn *net.UnixConn, inv []byte, present func() bool) (*N1Commission, error) {
	h := n1Handoff{conn, ctx, present}
	if !h.active() || draftDigest(inv) != pilotInventory {
		return nil, errInstallation
	}
	if _, err := n1Directory(fs.controller, fs.controllerID, fs.controllerGroup, 0700); err != nil {
		return nil, err
	}
	// Abrupt termination can leave an unpublished seed in a pending file.
	// Check this before creating our own temporary file.
	entries, err := os.ReadDir(fs.controller)
	if err != nil || len(entries) != 1 || entries[0].Name() != "expected.json" {
		return nil, errInstallation
	}
	disk, err := readN1File(filepath.Join(fs.controller, "expected.json"), fs.controllerID, fs.controllerGroup, 0600)
	if err != nil || !bytes.Equal(disk, inv) {
		return nil, errInstallation
	}
	fresh := func() bool { return fs.unused() && h.active() }
	if !fresh() {
		return nil, errInstallation
	}
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	seed := private.Seed()
	defer clear(seed)
	if err = publishN1File(filepath.Join(fs.controller, "issuer"), seed, 0600, fresh); err != nil {
		clear(private)
		return nil, err
	}
	var pin [32]byte
	if !h.write(n1RootKey, pub) || !h.expect(n1PermitPin, pin[:]) {
		clear(private)
		return nil, errInstallation
	}
	guard := func() bool {
		p, digest, e := fs.permit()
		return e == nil && digest == hex.EncodeToString(pin[:]) && bytes.Equal(p.Root, pub) && h.active()
	}
	if !guard() {
		clear(private)
		return nil, errInstallation
	}
	link := &n1LiveCommission{n1Handoff: h, files: fs, key: private}
	return &N1Commission{used: new(atomic.Bool), root: pub, signer: private, inventory: bytes.Clone(inv), current: guard, link: link}, nil
}

func (c *N1Commission) Close() {
	if c != nil && c.link != nil {
		c.link.conn.Close()
		clear(c.link.key)
	}
}

func (l *n1LiveCommission) announce(nonce [32]byte) bool {
	if !l.write(n1Nonce, nonce[:]) || !l.expect(n1ConsentReady, nil) {
		return false
	}
	l.nonce = nonce
	return true
}

func (c *N1Commission) Publish(ctx context.Context, candidate N1Candidate, peer func() bool) error {
	l := c.link
	if l == nil || l.publishOnce.Swap(true) || l.nonce == [32]byte{} || l.nonce != candidate.Consent.Challenge || peer == nil {
		return errInstallation
	}
	live := func() bool { return ctx.Err() == nil && c.current() && peer() && ctx.Err() == nil }
	if !live() {
		return errInstallation
	}
	if err := l.files.saveCandidate(candidate, c.inventory, live); err != nil {
		return err
	}
	if !l.write(n1CandidateReady, nil) || !l.expect(n1CheckPeer, nil) || !live() || !l.write(n1CommitReady, nil) {
		return errInstallation
	}
	if !l.expect(n1Committed, nil) {
		return errInstallation
	}
	saved, err := l.files.readCurrent(c.inventory)
	if err != nil || !bytes.Equal(saved.Package, candidate.Package) {
		return errInstallation
	}
	l.published.Store(true)
	return nil
}
