//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"context"
	"database/sql"
	"errors"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func (s *N1Stores) create(ctx context.Context, grant *n1Creation) error {
	if s == nil || s.launch.Restart || s.fresh == nil {
		return errInstallation
	}
	release, err := s.Acquire(ctx)
	if err != nil {
		return err
	}
	defer release()
	return grant.apply(ctx, s, func() error {
		if err := n1CleanFiles(s.spec, true); err != nil {
			return err
		}
		check := func(ctx context.Context) error {
			if grant.active != nil && !grant.active() {
				return errInstallation
			}
			return s.current(ctx)
		}
		if err := check(ctx); err != nil {
			return err
		}
		if err := createManagedFiles(n1HeadPath(s.spec)); err != nil {
			return err
		}
		validate := func() error { return n1CleanFiles(s.spec, false) }
		err := createManagedStores(ctx, s.spec, validate, func(conn *sql.Conn) error {
			if err := attachN1Head(ctx, conn, s.spec); err != nil {
				return err
			}
			if !bytes.Equal(s.launch.Spec.Bytes(), s.spec.Bytes()) {
				return errInstallation
			}
			return installN1Rows(ctx, conn, s.launch.Spec, s.launch.Signature, s.candidate, s.inventory, check)
		})
		if err == nil && grant.finish != nil {
			err = grant.finish()
		}
		if err == nil {
			s.fresh.Store(true)
		}
		return err
	})
}

// The initial, unspent open belongs to the same launch that just created
// the stores. All later opens require the original spent reservation.
type N1Opened struct {
	pins             n1FileSet
	Controller       *first.Controller
	policy           *PolicyStore
	control, journal *sql.DB
}

func (o *N1Opened) Close() error {
	return errors.Join(o.policy.Close(), o.control.Close(), o.journal.Close())
}

func (s *N1Stores) open(ctx context.Context, reopen bool) (*N1Opened, error) {
	if s == nil || (!reopen && (s.fresh == nil || !s.fresh.Swap(false))) {
		return nil, errInstallation
	}
	release, err := s.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	if err := n1CleanFiles(s.spec, false); err != nil {
		return nil, err
	}
	pins, err := pinN1Files(s.spec)
	if err != nil {
		return nil, err
	}
	control, journal, err := openFirstFiles(ctx, s.spec)
	if err != nil {
		return nil, err
	}
	policy, err := openPolicyRows(ctx, s.spec)
	if err != nil {
		control.Close()
		journal.Close()
		return nil, err
	}
	o := &N1Opened{pins: pins, policy: policy, control: control, journal: journal}
	if err = s.bindHead(ctx, o, pins); err != nil {
		o.Close()
		return nil, err
	}
	if err = s.checkRetained(ctx, o, reopen); err != nil {
		o.Close()
		return nil, err
	}
	return o, nil
}

func (s *N1Stores) checkRetained(ctx context.Context, o *N1Opened, reopen bool) error {
	tx, err := o.policy.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = o.policy.checkHead(ctx, tx, false); err != nil {
		return err
	}
	project := s.spec.Caller.ProjectId
	data, err := draftRuleState(ctx, tx, project)
	if err != nil || !bytes.Equal(data, s.candidate.Package) || !firstSame(ctx, tx, project, "uc01-first-state", s.spec.State) {
		return errInstallation
	}
	if err = s.checkReservation(ctx, o, tx, reopen); err != nil {
		return err
	}
	return s.current(ctx)
}
