package gateway

import (
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (operation *planningSaveOperation) matchesCheckpointContext(checkpoint *brokercontracts.PlanningSaveCheckpoint) bool {
	context, err := brokercontracts.DecodePlanningOwnerContext(checkpoint.OwnerContextBase64)
	if err != nil {
		return false
	}
	queued, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](context.Fields["queued"], nil)
	if err != nil || !slices.Equal(queued, checkpoint.Queued) {
		return false
	}
	admission, validAdmission := context.Fields["admission"].(modelvalue.Record)
	work, validWork := context.Fields["work"].(modelvalue.Record)
	if !validAdmission || !validWork || admission.Type != "SysengUC02TrustedEvents::TrustedPlanningContinuation" ||
		admission.Fields["invocationId"] != operation.expected.Exchange.InvocationId ||
		admission.Fields["requestIdentity"] != operation.expected.PlanningRequestId ||
		admission.Fields["authenticatedCaller"] != operation.expected.Caller.PrincipalId ||
		admission.Fields["admittedToOwner"] != true || context.Fields["order"] != "saveRetainedCandidate" {
		return false
	}
	pin, err := modelvalue.ToGo[*string](work.Fields["pin"], nil)
	if err != nil || !equalCheckpointPin(pin, operation.expected.PinnedRevisionKey) {
		return false
	}
	intent, validIntent := work.Fields["saveIntent"].(modelvalue.Record)
	if !validIntent || intent.Fields["invocationId"] != operation.expected.Exchange.InvocationId {
		return false
	}
	active, err := modelvalue.ToGo[brokercontracts.RequestEvidence](intent.Fields["record"], nil)
	if err != nil {
		return false
	}
	identity, err := brokercontracts.PlanningSavePayloadIdentity(operation.expected.Caller, pin, active)
	if err != nil || identity != operation.activeID {
		return false
	}
	candidate, err := modelvalue.ToGo[brokercontracts.ImplementationPlan](intent.Fields["candidate"], nil)
	if err != nil {
		return false
	}
	active.Closed = true
	active.Plan = &candidate
	identity, err = brokercontracts.PlanningSavePayloadIdentity(operation.expected.Caller, pin, active)
	return err == nil && identity == operation.expected.PayloadId
}

func equalCheckpointPin(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}
