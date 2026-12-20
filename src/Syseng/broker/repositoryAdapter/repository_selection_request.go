package repositoryAdapter

import (
	"context"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contractbase "github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
)

func selectionRequestBlocker(ctx context.Context, call *contracts.RepositorySelectionResolutionCall, resolve SelectionResolver) string {
	if strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return "repository selection exchange is incomplete"
	}
	if invalidSelectionCaller(call.Caller) {
		return "repository selection caller is invalid"
	}
	if ctx.Err() != nil {
		return "repository selection was cancelled"
	}
	if strings.TrimSpace(call.SnapshotKey) == "" {
		return "repository selection key is required"
	}
	if call.BindTraceGraph != nil && *call.BindTraceGraph {
		return "scope-only resolver cannot verify a trace graph binding"
	}
	if resolve == nil {
		return "repository selection resolver is unavailable"
	}
	return ""
}

func invalidSelectionCaller(caller contractbase.AuthenticatedCaller) bool {
	return strings.TrimSpace(caller.PrincipalId) == "" || strings.TrimSpace(caller.ProjectId) == "" ||
		(caller.Role != contractbase.CallerRoleAgent && caller.Role != contractbase.CallerRoleEngineer)
}
