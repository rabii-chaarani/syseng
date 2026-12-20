package broker

import (
	"bytes"
	"context"
	"crypto/ed25519"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

// Only the protected installer may supply this transition. A failed
// ordinary open never triggers renewal or provisions a replacement store.
func renewManaged(ctx context.Context, root ed25519.PublicKey, r first.Renewal, reader *repo.ImmutableGitReader, peers [2]first.Peer) error {
	r = r.Frozen()
	root = bytes.Clone(root)
	if err := checkInstallation(ctx, root, r.Next, r.Signature, reader); err != nil {
		return err
	}
	if !r.Authorized(root) {
		return first.ErrUnverified
	}
	control, journal, err := pr.OpenFirstStores(ctx, r.Next)
	if err != nil {
		return err
	}
	defer control.Close()
	defer journal.Close()
	c, err := first.NewController(ctx, r.Prior, peers, control, journal)
	if err != nil {
		return err
	}
	return c.Renew(ctx, root, r)
}
