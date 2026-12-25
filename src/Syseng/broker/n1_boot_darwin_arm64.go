//go:build syseng_codebasegraph && cgo

package broker

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

// Only the installed launcher supplies these inputs. No agent call can
// select a repository, activate the broker or request a renewal.
type n1BrokerStart struct {
	reviewOnly *atomic.Bool
	timeout    time.Duration
	launch     pr.N1Launch
	candidate  pr.N1Candidate
	inventory  []byte
	key        ed25519.PrivateKey
	peers      [2]first.Peer
	live       func() bool
	installer  *net.UnixConn
	renewal    *first.Renewal
}

func (b n1BrokerStart) open(ctx context.Context) (*managedInstallation, error) {
	if ctx == nil || ctx.Err() != nil || (b.installer == nil) == (b.renewal == nil) || !first.ValidN1Peers(b.peers) {
		return nil, first.ErrUnverified
	}
	if len(b.key) != ed25519.PrivateKeySize || !bytes.Equal(b.key.Public().(ed25519.PublicKey), b.launch.BrokerKey) {
		return nil, first.ErrUnverified
	}
	spec := b.launch.Spec.Frozen()
	stores, err := pr.BindN1Stores(ctx, b.launch, b.candidate, b.inventory, b.live)
	if err != nil {
		return nil, err
	}
	reader, err := repo.NewCodebaseGraphReader()
	if err != nil {
		return nil, err
	}
	if err = checkInstallation(ctx, b.candidate.Anchor.Root, spec, b.launch.Signature, reader); err != nil {
		return nil, err
	}
	if b.installer != nil {
		if err = stores.Initialize(ctx, b.installer, b.key); err != nil {
			return nil, err
		}
	}
	opened, err := stores.Start(ctx, b.peers, b.renewal)
	if err != nil {
		return nil, err
	}
	policy, journal := opened.Records()
	m := &managedInstallation{spec: spec, reader: reader, store: policy, controller: opened.Controller, journal: journal}
	lifetime, cancel := context.WithCancel(ctx)
	m.lifetime = lifetime
	stop, err := m.start(lifetime)
	if err != nil {
		cancel()
		opened.Close()
		return nil, err
	}
	retired := make(chan error, 1)
	go func() {
		err := stores.WaitRevoked(lifetime)
		if err == nil {
			cancel()
			err = m.Revoke(ctx)
		} else if lifetime.Err() != nil {
			err = nil
		}
		cancel()
		retired <- err
	}()
	m.close = sync.OnceValue(func() error {
		cancel()
		stop()
		return errors.Join(<-retired, opened.Close())
	})
	return m, nil
}
