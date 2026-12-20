package broker

import (
	"reflect"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Generated contracts use value receivers, so a port can carry either form.
// Snapshot the request's identifying fields before the handler receives it.
func contractValue(value any) any {
	return reflect.Indirect(reflect.ValueOf(value)).Interface()
}

func matchesEngineerReply(request any, reply api.WorkflowReply) bool {
	value := contractValue(reply)
	switch call := request.(type) {
	case api.InvestigateFeature:
		_, ok := value.(api.InvestigationReply)
		return ok
	case api.ReviewDesign:
		_, ok := value.(api.DesignReviewReply)
		return ok
	case api.ExerciseScenario:
		_, ok := value.(api.ScenarioExerciseReply)
		return ok
	case api.TraceCorrespondences:
		_, ok := value.(api.CorrespondenceReply)
		return ok
	case api.VerifyLinkedBehaviour:
		_, ok := value.(api.LinkedVerificationReply)
		return ok
	case api.RequestEarlySimulation:
		result, ok := value.(api.EarlySimulationReply)
		return ok && strings.TrimSpace(result.Target.AttemptId) != "" && result.Target.Revision == call.Revision && result.Target.ScenarioId == call.ScenarioId
	case api.StartPlanning:
		result, ok := value.(api.PlanningReply)
		return ok && strings.TrimSpace(result.RequestId) != ""
	case api.ContinuePlanning:
		result, ok := value.(api.PlanningReply)
		return ok && strings.TrimSpace(call.RequestId) != "" && result.RequestId == call.RequestId
	case bc.ConfigurePlanningRules:
		_, ok := value.(api.PlanningRuleReply)
		return ok
	default:
		return false
	}
}
