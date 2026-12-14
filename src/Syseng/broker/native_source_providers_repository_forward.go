package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func forwardNativeRepositoryEvidence(ctx context.Context, service nativeSourceRepositoryProvider, request brokercontracts.RepositoryEvidenceCall,
	results chan<- *brokercontracts.RepositoryEvidenceResult,
) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case service.requests <- request:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result := <-service.results:
		copy := result
		select {
		case <-ctx.Done():
			return ctx.Err()
		case results <- &copy:
			return nil
		}
	}
}
