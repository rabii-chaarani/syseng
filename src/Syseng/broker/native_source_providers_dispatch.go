package broker

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func nativeSourceWorkflowDispatch(invocationID string, call contracts.AgentDispatch, request contracts.GenerateSource,
	scope brokercontracts.EvidenceScope, selection *brokercontracts.BoundModelSelection,
	readFailure *brokercontracts.SourceGenerationSelectionReadFailure,
) brokercontracts.WorkflowDispatch {
	attempt := call.Attempt
	fingerprint := *attempt.RequestFingerprint
	attempt.RequestFingerprint = &fingerprint
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId: invocationID, Caller: attempt.Caller, Attempt: &attempt, Request: request,
		RepositoryEvidenceScope: &scope,
	}
	if selection != nil {
		bound := *selection
		dispatch.ModelEvidenceSelection = &bound
	}
	if readFailure != nil {
		failure := *readFailure
		dispatch.SourceGenerationSelectionReadFailure = &failure
	}
	return dispatch
}
