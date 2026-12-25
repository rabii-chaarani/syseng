//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"io"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

func (b n1BrokerStart) confirmRestart(ctx context.Context) error {
	if !b.launch.Restart || b.installer == nil || !first.ValidN1Peers(b.peers) {
		return first.ErrUnverified
	}
	stores, err := pr.BindN1Stores(ctx, b.launch, b.candidate, b.inventory, b.live)
	if err != nil {
		return err
	}
	renewal, err := stores.RequestRenewal(ctx, b.installer, b.key)
	if err != nil {
		return err
	}
	if err = stores.VerifyRestart(ctx, b.peers, renewal, dc.ValidateN1Decision); err != nil {
		return err
	}
	if err = stores.ConfirmRestart(ctx, b.installer); err != nil {
		return err
	}
	var extra [1]byte
	if n, e := b.installer.Read(extra[:]); n != 0 || e != io.EOF {
		return first.ErrUnverified
	}
	return ctx.Err()
}
