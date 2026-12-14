package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func forwardNativeModelEvidence(ctx context.Context, service nativeSourceModelProvider, request brokercontracts.ModelEvidenceCall,
	results chan<- *brokercontracts.ModelEvidenceResult,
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
