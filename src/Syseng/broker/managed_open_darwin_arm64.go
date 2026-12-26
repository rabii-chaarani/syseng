package broker

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

type managedInstallation struct {
	lifetime         context.Context
	spec             first.InstallSpec
	reader           *repo.ImmutableGitReader
	serving          sync.Mutex
	store            *pr.PolicyStore
	controller       *first.Controller
	journal, control *sql.DB
	gate             *gateway.OperationGateway
	close            func() error
}

func openManaged(ctx context.Context, root ed25519.PublicKey, s first.InstallSpec, sig []byte, reader *repo.ImmutableGitReader, peers [2]first.Peer) (*managedInstallation, error) {
	s = s.Frozen()
	if err := checkInstallation(ctx, root, s, sig, reader); err != nil {
		return nil, err
	}
	control, journal, err := pr.OpenFirstStores(ctx, s)
	if err != nil {
		return nil, err
	}
	inst, err := activateManaged(ctx, s, peers, control, journal)
	if err != nil {
		control.Close()
		journal.Close()
		return nil, err
	}
	inst.reader = reader
	return inst, nil
}

func activateManaged(ctx context.Context, s first.InstallSpec, peers [2]first.Peer, control, journal *sql.DB) (*managedInstallation, error) {
	controller, err := first.NewController(ctx, s, peers, control, journal)
	if err != nil {
		return nil, err
	}
	db, err := pr.OpenManagedPolicyStore(ctx, s)
	if err != nil {
		return nil, err
	}
	inst := &managedInstallation{spec: s, store: db, controller: controller, journal: journal, control: control}
	stop, err := inst.start(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}
	inst.close = sync.OnceValue(func() error { stop(); return errors.Join(db.Close(), control.Close(), journal.Close()) })
	return inst, nil
}

func (m *managedInstallation) Close() error                     { return m.close() }
func (m *managedInstallation) Revoke(ctx context.Context) error { return m.controller.Revoke(ctx) }
