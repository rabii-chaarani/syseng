package broker

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (service nativeSourceModelProvider) bridge(ctx context.Context,
	requests <-chan *brokercontracts.ModelEvidenceCall,
	results chan<- *brokercontracts.ModelEvidenceResult,
) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case request := <-requests:
			if request == nil {
				return errors.New("UC05 owner sent an empty model evidence request")
			}
			if err := forwardNativeModelEvidence(ctx, service, *request, results); err != nil {
				return err
			}
		}
	}
}
