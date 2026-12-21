package modeladapter

import (
	"context"
	"os"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) inspectContractSetup(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	if os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") != "1" {
		return blocked(call.Scope, "artifact setup contract inspection is disabled")
	}
	if ctx == nil {
		return blocked(call.Scope, "artifact setup contract inspection requires a context")
	}
	if ctx.Err() != nil {
		return blocked(call.Scope, "artifact setup contract inspection was canceled")
	}
	if call.Operation != contracts.ModelEvidenceOperationInspectSourceGeneration {
		return blocked(call.Scope, "artifact setup contract inspection requires inspectSourceGeneration")
	}
	if call.Scope != a.Scope {
		return blocked(call.Scope, "model evidence scope does not match the selected snapshot")
	}
	if strings.TrimSpace(a.Scope.ProjectId) == "" || strings.TrimSpace(a.Scope.SnapshotId) == "" {
		return blocked(call.Scope, "model adapter scope is not configured")
	}
	root, entry, refusal := a.sourceGenerationEntry(call)
	if refusal != nil {
		return *refusal
	}
	if refusal := readSourceGenerationEntry(ctx, call.Scope, root, entry); refusal != nil {
		return *refusal
	}
	return a.exportContractSetup(ctx, call, root, entry)
}
