//go:build syseng_codebasegraph && cgo

package broker

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"net"
	"os"
	"sync/atomic"
	"time"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// N1BrokerTicket is delivered only on the inherited installer connection.
// It carries no role signing keys and cannot itself authorize creation.
type N1BrokerTicket struct {
	Launch    pr.N1Launch
	Candidate pr.N1Candidate
	Inventory []byte
	Secrets   [2][32]byte

	InvocationTimeout time.Duration
}

func RunN1Broker(ctx context.Context, t N1BrokerTicket, key ed25519.PrivateKey, installer *net.UnixConn, review *net.UnixListener) error {
	defer clear(t.Secrets[:])
	if ctx == nil || ctx.Err() != nil || (review == nil) != t.Launch.Restart || review != nil && review.Addr().String() != n1ReviewSocket || t.InvocationTimeout <= 0 ||
		os.Geteuid() != 461 || os.Getegid() != 461 || os.Getpid() != t.Launch.Broker.PID ||
		installer == nil || pr.CheckN1Installer(installer) != nil || t.Secrets[0] == t.Secrets[1] || len(key) != ed25519.PrivateKeySize ||
		!bytes.Equal(key.Public().(ed25519.PublicKey), t.Launch.BrokerKey) {
		return first.ErrUnverified
	}
	deadline, ok := ctx.Deadline()
	if !ok || review != nil && review.SetDeadline(deadline) != nil {
		return first.ErrUnverified
	}
	root, err := t.Launch.InstalledRoot()
	if err != nil || !bytes.Equal(root, t.Candidate.Anchor.Root) {
		return first.ErrUnverified
	}
	var endpoints [2]*first.N1MachEndpoint
	b := n1BrokerStart{launch: t.Launch, candidate: t.Candidate, inventory: t.Inventory, key: key, installer: installer, timeout: t.InvocationTimeout}
	for i, secret := range t.Secrets {
		pin, e := t.Launch.Pin(i, secret, true)
		if e != nil {
			return e
		}
		ep, e := first.ListenN1Mach(pin, root, t.Launch.Spec, t.Launch.Signature, i, key)
		if e != nil {
			return e
		}
		defer ep.Close()
		endpoints[i], b.peers[i] = ep, ep
	}
	for _, ep := range endpoints {
		if err = ep.Accept(ctx); err != nil {
			return err
		}
	}
	if t.Launch.Restart {
		b.live = func() bool {
			return endpoints[0].Active() && endpoints[1].Active() && pr.CheckN1Installer(installer) == nil
		}
		return b.confirmRestart(ctx)
	}
	// Only the Mach delivery requirement expires at the one-way handoff.
	// The signed role processes, current installation and original engineer
	// connection remain mandatory through every private review operation.
	b.reviewOnly = new(atomic.Bool)
	b.live = func() bool { return b.reviewOnly.Load() || (endpoints[0].Active() && endpoints[1].Active()) }
	stop := context.AfterFunc(ctx, func() { review.Close() })
	defer stop()
	conn, err := review.AcceptUnix()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err = review.SetDeadline(time.Time{}); err != nil {
		return err
	}
	return b.runWithReview(ctx, review, conn)
}
