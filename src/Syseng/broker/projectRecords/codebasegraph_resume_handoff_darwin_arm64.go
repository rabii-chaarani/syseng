//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"net"
	"os"
	"path/filepath"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func ServeN1Renewal(ctx context.Context) error {
	h, e := n1ControllerPipe(ctx)
	if e != nil {
		return e
	}
	defer h.conn.Close()
	fs := installedN1Files()
	inv, e := fs.inventory()
	if e != nil {
		return e
	}
	c, e := fs.readCurrent(inv)
	if e != nil {
		return e
	}
	p, _, e := fs.permit()
	if e != nil || !h.active() {
		return errInstallation
	}
	seed, e := readN1File(filepath.Join(fs.controller, "issuer"), 462, 462, 0600)
	defer clear(seed)
	if e != nil || len(seed) != ed25519.SeedSize {
		return errInstallation
	}
	key := ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	if !bytes.Equal(key.Public().(ed25519.PublicKey), p.Root) {
		return errInstallation
	}
	var launch N1Launch
	current := func() bool { return fs.liveRoles(launch, p) && fs.verifySupplied(c, inv) == nil && h.active() }
	e = h.confirmRoles(key, c.Anchor.TransitionDigest, func(pins N1RoleSet) (N1Launch, error) {
		next, err := pins.manifest(p, c.Anchor.TransitionDigest, os.Getpid(), first.PilotProcessIdentity)
		if err != nil {
			return N1Launch{}, err
		}
		next.Restart = true
		launch = next
		if !current() {
			return N1Launch{}, errInstallation
		}
		return next, nil
	})
	if e != nil {
		return e
	}
	launch.sign(key, c.Anchor.TransitionDigest)
	return h.signRenewal(launch, p.Root, key, current)
}
func (h n1Handoff) signRenewal(launch N1Launch, root ed25519.PublicKey, key ed25519.PrivateKey, current func() bool) error {
	var q n1Prior
	data := make([]byte, binary.Size(q))
	if !h.expect(n1PriorRequest, data) {
		return errInstallation
	}
	if _, e := binary.Decode(data, binary.BigEndian, &q); e != nil {
		return errInstallation
	}
	r, e := q.renewal(launch, root)
	if e != nil || !current() {
		return errInstallation
	}
	if !h.write(n1Renewed, ed25519.Sign(key, r.Bytes())) {
		return errInstallation
	}
	clear(key)
	return h.confirmLaunchComplete()
}

// FinishRenewal forwards only the signed previous role tuple and the
// current receipt. No review details or store handles enter the installer.
func (g *N1InstallGrant) FinishRenewal(ctx context.Context, pipe *net.UnixConn) error {
	if g == nil || !g.restart || g.used == nil || g.used.Swap(true) || g.bound == nil || g.bound.Load() == nil || pipe == nil || ctx == nil {
		return errInstallation
	}
	l := g.bound.Load().frozen()
	fs := installedN1Files()
	p, _, e := fs.permit()
	if e != nil || !l.Restart || !l.signed(p, g.receipt) {
		return errInstallation
	}
	h := n1Handoff{pipe, ctx, func() bool { return g.current() && N1JobPeer(ctx, pipe, l.Broker.PID) && fs.liveLaunch(l, p) }}
	return h.forwardRenewal(g.controller, l, p.Root)
}
func (h n1Handoff) forwardRenewal(controller n1Handoff, l N1Launch, root ed25519.PublicKey) error {
	var q n1Prior
	raw := make([]byte, binary.Size(q))
	if !h.expect(n1PriorRequest, raw) {
		return errInstallation
	}
	if _, err := binary.Decode(raw, binary.BigEndian, &q); err != nil {
		return errInstallation
	}
	r, e := q.renewal(l, root)
	if e != nil || !h.active() || !controller.write(n1PriorRequest, raw) {
		return errInstallation
	}
	r.Permit = make([]byte, ed25519.SignatureSize)
	if !controller.expect(n1Renewed, r.Permit) || !r.Authorized(root) || !h.write(n1Renewed, r.Permit) || !h.expect(n1Verified, nil) {
		return errInstallation
	}
	return controller.finishLaunch()
}

func (s *N1Stores) ConfirmRestart(ctx context.Context, pipe *net.UnixConn) error {
	if s == nil || !s.launch.Restart || pipe == nil {
		return errInstallation
	}
	peer, err := s.files.installerPeer(pipe)
	if err != nil {
		return err
	}
	h := n1Handoff{pipe, ctx, peer}
	if !h.write(n1Verified, nil) {
		return errInstallation
	}
	return nil
}
