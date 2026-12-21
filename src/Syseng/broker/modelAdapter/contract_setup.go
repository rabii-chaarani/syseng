package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// InspectContracts projects the declaration-only profile on an enrolled snapshot.
func (a Adapter) InspectContracts(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	exchange := copyContractSetupExchange(call.Exchange)
	result := a.inspectContractSetup(ctx, call)
	result.Exchange = exchange
	return result
}

func copyContractSetupExchange(exchange *contracts.EvidenceExchange) *contracts.EvidenceExchange {
	if exchange == nil {
		return nil
	}
	copy := *exchange
	return &copy
}
