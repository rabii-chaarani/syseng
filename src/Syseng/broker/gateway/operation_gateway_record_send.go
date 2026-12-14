package gateway

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sendRecordSelection(ctx context.Context, port chan<- *brokercontracts.RecordSelection, selection *brokercontracts.RecordSelection) (sent bool, err error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	// The records peer may close its selection channel during teardown.
	defer func() {
		if recover() != nil {
			sent, err = false, ctx.Err()
		}
	}()
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case port <- selection:
		return true, nil
	}
}
