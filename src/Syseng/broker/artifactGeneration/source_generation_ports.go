package artifactgeneration

import (
	"context"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func receiveSourceValue[T any](ctx context.Context, lane <-chan T, name string) (T, error) {
	var zero T
	if lane == nil {
		return zero, fmt.Errorf("UC05 %s port is missing", name)
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case value, open := <-lane:
		if !open {
			return zero, fmt.Errorf("UC05 %s port closed", name)
		}
		return value, ctx.Err()
	}
}

func matchesSourceExchange(received *brokercontracts.EvidenceExchange, observedScope brokercontracts.EvidenceScope,
	expected brokercontracts.EvidenceExchange, selection brokercontracts.BoundModelSelection) bool {
	return received != nil && *received == expected && observedScope == selection.Scope
}
