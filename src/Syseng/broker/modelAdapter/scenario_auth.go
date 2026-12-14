package modeladapter

import (
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
)

func (a *Adapter) validateExerciseModelCall(call *contracts.ScenarioModelResolutionCall) string {
	if !validEvidenceExchange(call.Exchange) {
		return "exercise model resolution exchange is incomplete"
	}
	if strings.TrimSpace(a.Scope.ProjectId) == "" || strings.TrimSpace(a.Scope.SnapshotId) == "" {
		return "model adapter scope is not configured"
	}
	if strings.TrimSpace(call.Caller.PrincipalId) == "" || strings.TrimSpace(call.Caller.ProjectId) == "" {
		return "authenticated exercise caller is incomplete"
	}
	if call.Caller.Role != contractbase.CallerRoleEngineer {
		return "authenticated exercise caller role is unsupported"
	}
	if call.Caller.ProjectId != a.Scope.ProjectId {
		return "authenticated exercise caller project does not match the configured project"
	}
	if strings.TrimSpace(call.ModelKey) == "" {
		return "exercise model key is required"
	}
	return ""
}
