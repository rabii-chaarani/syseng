//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"sync/atomic"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

const (
	n1SetupChallenge byte = 32 + iota
	n1SetupProof
	n1SetupAllowed
	n1SetupCreated
	n1SetupConfirmed
	n1SetupAccepted
)

// N1InstallGrant exists only for the installer that completed fresh enrollment.
// There is deliberately no constructor from a persisted permit or receipt.
type N1InstallGrant struct {
	restart    bool
	controller n1Handoff
	requested  *atomic.Bool
	bound      *atomic.Pointer[N1Launch]
	used       *atomic.Bool
	current    func() bool
	child      int
	receipt    string
}

func (g *N1InstallGrant) Authorize(ctx context.Context, pipe *net.UnixConn) error {
	if g == nil || g.restart || g.used == nil || g.used.Load() || g.bound == nil || g.bound.Load() == nil {
		return errInstallation
	}
	if ctx == nil || pipe == nil || os.Geteuid() != 0 || os.Getegid() != 0 || bindN1Lifetime(ctx, pipe) != nil {
		g.used.Store(true)
		return errInstallation
	}
	l := g.bound.Load().frozen()
	fs := installedN1Files()
	present := func() bool {
		if l.Controller.PID != g.child || n1RootPID(pipe) != l.Broker.PID || !n1RunningJob(ctx, l.Broker.PID) {
			return false
		}
		p, _, err := fs.permit()
		return err == nil && l.signed(p, g.receipt) && registeredPilotStores(461, 461, l.Spec) && fs.liveLaunch(l, p)
	}
	if err := g.offer(n1Handoff{pipe, ctx, present}, l); err != nil {
		return err
	}
	return g.controller.finishLaunch()
}

// The shim's connection alone is insufficient. The signed post-exec broker
// must prove its key for this exact enrollment while the job is still live.
func (g *N1InstallGrant) offer(h n1Handoff, l N1Launch) error {
	if g.used == nil || g.used.Swap(true) || g.current == nil || !g.current() || len(l.BrokerKey) != ed25519.PublicKeySize {
		return errInstallation
	}
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil || !h.write(n1SetupChallenge, nonce[:]) {
		return errInstallation
	}
	var proof [ed25519.SignatureSize]byte
	if !h.expect(n1SetupProof, proof[:]) || !ed25519.Verify(l.BrokerKey, n1SetupMessage(l, nonce), proof[:]) || !g.current() {
		return errInstallation
	}
	if !h.write(n1SetupAllowed, nonce[:]) || !h.expect(n1SetupCreated, nil) || !g.current() {
		return errInstallation
	}
	if !h.write(n1SetupConfirmed, nonce[:]) || !h.expect(n1SetupAccepted, nil) {
		return errInstallation
	}
	return nil
}

func n1SetupMessage(l N1Launch, nonce [32]byte) []byte {
	msg := append([]byte("syseng/first-needs/setup/v1\x00"), nonce[:]...)
	msg = append(msg, l.Proof...)
	return append(msg, n1Manifest(l.Spec)...)
}

func (s *N1Stores) Initialize(ctx context.Context, pipe *net.UnixConn, key ed25519.PrivateKey) error {
	if s == nil || ctx == nil || pipe == nil || s.launch.Broker.PID != os.Getpid() || bindN1Lifetime(ctx, pipe) != nil {
		return errInstallation
	}
	peer, err := s.files.installerPeer(pipe)
	if err != nil {
		return err
	}
	return s.initialize(ctx, n1Handoff{pipe, ctx, peer}, key)
}

func (s *N1Stores) initialize(ctx context.Context, h n1Handoff, key ed25519.PrivateKey) error {
	if len(key) != ed25519.PrivateKeySize || !bytes.Equal(key.Public().(ed25519.PublicKey), s.launch.BrokerKey) {
		return errInstallation
	}
	var nonce [32]byte
	if !h.expect(n1SetupChallenge, nonce[:]) || nonce == [32]byte{} {
		return errInstallation
	}
	grant := &n1Creation{session: s, used: new(atomic.Bool), manifest: n1Manifest(s.spec)}
	grant.consume = func(context.Context) error {
		proof := ed25519.Sign(key, n1SetupMessage(s.launch, nonce))
		var allowed [32]byte
		if !h.write(n1SetupProof, proof) || !h.expect(n1SetupAllowed, allowed[:]) || allowed != nonce || !h.active() {
			return errInstallation
		}
		return nil
	}
	grant.active = h.active
	grant.finish = func() error {
		var confirmed [32]byte
		if !h.write(n1SetupCreated, nil) || !h.expect(n1SetupConfirmed, confirmed[:]) || confirmed != nonce || !h.write(n1SetupAccepted, nil) {
			return errInstallation
		}
		return nil
	}
	return s.create(ctx, grant)
}

// BindRoles runs in the original installer. The broker gets the public
// package and signed launch only after independent controller confirmation.
func (g *N1InstallGrant) BindRoles(ctx context.Context, pipe *net.UnixConn, pins N1RoleSet) (N1Launch, N1Candidate, error) {
	if g == nil || g.requested == nil || g.requested.Swap(true) || ctx == nil || pipe == nil || os.Geteuid() != 0 || os.Getegid() != 0 || !g.current() {
		return N1Launch{}, N1Candidate{}, errInstallation
	}
	fs := installedN1Files()
	p, _, err := fs.permit()
	if err != nil {
		return N1Launch{}, N1Candidate{}, err
	}
	l, err := pins.manifest(p, g.receipt, g.child, first.PilotProcessIdentity)
	l.Restart = g.restart
	valid := func() bool {
		return g.current() && n1RootPID(pipe) == l.Broker.PID && n1RunningJob(ctx, l.Broker.PID) && fs.liveLaunch(l, p)
	}
	if err != nil || !valid() || g.controller.requestRoles(pins, &l, p, g.receipt) != nil || !valid() {
		return N1Launch{}, N1Candidate{}, errInstallation
	}
	inv, err := fs.inventory()
	if err != nil {
		return N1Launch{}, N1Candidate{}, err
	}
	c, err := fs.readCurrent(inv)
	if err != nil || c.Anchor.TransitionDigest != g.receipt {
		return N1Launch{}, N1Candidate{}, errInstallation
	}
	frozen := l.frozen()
	g.bound.Store(&frozen)
	return l, c, nil
}
