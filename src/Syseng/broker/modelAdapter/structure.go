package modeladapter

import (
	"context"
	"os"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) inspectStructure(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	if os.Getenv(artifactSetupFlag) != "1" {
		return blocked(call.Scope, "component structure inspection disabled by configuration")
	}
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return blocked(call.Scope, "component structure inspection requires a complete exchange")
	}
	if err := ctx.Err(); err != nil {
		return blocked(call.Scope, "component structure inspection was canceled")
	}
	root, err := a.snapshotRoot()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	entry, err := canonicalModelEntry(root, call.ModelEntry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if entry != call.ModelEntry {
		return blocked(call.Scope, "component structure model entry is not canonical")
	}
	export, err := a.openModelAPI(ctx, root, entry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	model, err := export.projectSubmittedStructure()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if ctx.Err() != nil {
		return blocked(call.Scope, "component structure inspection was canceled")
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, SubmittedModel: &model}
}
