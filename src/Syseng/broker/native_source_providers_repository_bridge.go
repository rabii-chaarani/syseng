package broker

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (service nativeSourceRepositoryProvider) bridge(ctx context.Context,
	requests <-chan *brokercontracts.RepositoryEvidenceCall,
	results chan<- *brokercontracts.RepositoryEvidenceResult,
) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case request := <-requests:
			if request == nil {
				return errors.New("UC05 owner sent an empty repository evidence request")
			}
			if err := forwardNativeRepositoryEvidence(ctx, service, *request, results); err != nil {
				return err
			}
		}
	}
}
