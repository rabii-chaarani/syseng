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
	case api.RequestEarlySimulation:
		result, ok := value.(api.EarlySimulationReply)
		return ok && strings.TrimSpace(result.Target.AttemptId) != "" && result.Target.Revision == call.Revision && result.Target.ScenarioId == call.ScenarioId
	case api.StartPlanning:
		result, ok := value.(api.PlanningReply)
		return ok && strings.TrimSpace(result.RequestId) != ""
	case api.ContinuePlanning:
		result, ok := value.(api.PlanningReply)
		return ok && strings.TrimSpace(call.RequestId) != "" && result.RequestId == call.RequestId
	default:
		want, known := engineerReplyTypes[reflect.TypeOf(request)]
		return known && reflect.TypeOf(value) == want
	}
}

// Operations without response identifiers are correlated by their reply type
// on the invocation's private port.
var engineerReplyTypes = map[reflect.Type]reflect.Type{
	reflect.TypeFor[api.InvestigateFeature]():    reflect.TypeFor[api.InvestigationReply](),
	reflect.TypeFor[api.ReviewDesign]():          reflect.TypeFor[api.DesignReviewReply](),
	reflect.TypeFor[api.ExerciseScenario]():      reflect.TypeFor[api.ScenarioExerciseReply](),
	reflect.TypeFor[api.TraceCorrespondences]():  reflect.TypeFor[api.CorrespondenceReply](),
	reflect.TypeFor[api.VerifyLinkedBehaviour](): reflect.TypeFor[api.LinkedVerificationReply](),
	reflect.TypeFor[bc.ConfigurePlanningRules](): reflect.TypeFor[api.PlanningRuleReply](),
}
