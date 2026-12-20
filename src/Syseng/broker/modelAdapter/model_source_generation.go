package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) inspectSourceGeneration(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	root, entry, refusal := a.sourceGenerationEntry(call)
	if refusal != nil {
		return *refusal
	}
	if refusal := readSourceGenerationEntry(ctx, call.Scope, root, entry); refusal != nil {
		return *refusal
	}
	return a.exportSourceGeneration(ctx, call, root, entry)
}
