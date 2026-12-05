package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func validatePreparationEnvelope(call contracts.ModelEvidenceCall, scope contracts.EvidenceScope) string {
	if call.Scenario == nil {
		return "prepare exercise operation requires a scenario request"
	}
	if call.Exchange == nil || !validEvidenceExchange(*call.Exchange) {
		return "scenario preparation exchange is incomplete"
	}
	if call.Scope != scope {
		return "scenario preparation scope does not match the selected snapshot"
	}
	if scope.ProjectId == "" || scope.SnapshotId == "" {
		return "model adapter scope is not configured"
	}
	return ""
}
