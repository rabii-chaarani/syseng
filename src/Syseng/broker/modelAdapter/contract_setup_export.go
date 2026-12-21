package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) exportContractSetup(ctx context.Context, call contracts.ModelEvidenceCall, root, entry string) contracts.ModelEvidenceResult {
	receipt, refusal := a.contractSetupReceipt(ctx, call, root, entry)
	if refusal != nil {
		return *refusal
	}
	if ctx.Err() != nil {
		return blocked(call.Scope, "artifact setup contract inspection was canceled")
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, SourceGeneration: receipt}
}
