//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

// Start never creates stores. A fresh session owns a single initial open.
// Restart requires a signed transition from the retained activation.
func (s *N1Stores) Start(ctx context.Context, peers [2]first.Peer) (*N1Opened, error) {
	return s.start(ctx, peers, nil, nil)
}
func (s *N1Stores) start(ctx context.Context, peers [2]first.Peer, renewal *first.Renewal, check n1DecisionCheck) (*N1Opened, error) {
	if s == nil || s.launch.Restart != (renewal != nil) || ctx == nil || ctx.Err() != nil {
		return nil, errInstallation
	}
	session := *s
	if renewal != nil {
		r := renewal.Frozen()
		if !n1Transition(s.spec, s.candidate.Anchor.Root, r) {
			return nil, errInstallation
		}
		renewal = &r
		session.spec = r.Prior
	}
	o, err := session.open(ctx, renewal != nil)
	if err != nil {
		return nil, err
	}
	guard := func(ctx context.Context) (func(), error) {
		release, err := s.Acquire(ctx)
		if err != nil {
			return nil, err
		}
		if !o.pins.current() {
			release()
			return nil, errInstallation
		}
		return release, nil
	}
	if renewal != nil {
		release, e := guard(ctx)
		if e != nil {
			o.Close()
			return nil, e
		}
		_, _, e = o.verifiedDecision(ctx, check)
		release()
		if e != nil {
			o.Close()
			return nil, e
		}
	}
	if err = o.startController(ctx, s.spec, s.candidate.Anchor.Root, peers, renewal, guard); err != nil {
		o.Close()
		return nil, err
	}
	return o, nil
}

func n1Transition(next installation, root ed25519.PublicKey, r first.Renewal) bool {
	return r.Receipt != "" && bytes.Equal(r.Next.Bytes(), next.Bytes()) && r.Authorized(root)
}

func (o *N1Opened) startController(ctx context.Context, next installation, root ed25519.PublicKey, peers [2]first.Peer, r *first.Renewal, guard func(context.Context) (func(), error)) error {
	controller := func(spec installation) (*first.Controller, error) {
		return first.NewN1Controller(ctx, spec, peers, o.control, o.journal, guard)
	}
	if r != nil {
		if !n1Transition(next, root, *r) {
			return errInstallation
		}
		prior, err := controller(r.Prior)
		if err != nil {
			return err
		}
		if err = prior.Renew(ctx, root, *r); err != nil {
			return err
		}
	}
	var err error
	o.Controller, err = controller(next)
	return err
}

func (o *N1Opened) Records() (*PolicyStore, *sql.DB) { return o.policy, o.journal }

// VerifyRestart never returns a policy store or exposes a business lane.
func (s *N1Stores) VerifyRestart(ctx context.Context, peers [2]first.Peer, r first.Renewal, check n1DecisionCheck) error {
	if s == nil || !s.launch.Restart || check == nil {
		return errInstallation
	}
	o, err := s.start(ctx, peers, &r, check)
	if err != nil {
		return err
	}
	verified := o.VerifyN1Decision(ctx, check)
	if e := o.Close(); e != nil {
		return e
	}
	return verified
}
