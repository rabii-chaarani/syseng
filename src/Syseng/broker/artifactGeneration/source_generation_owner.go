package artifactgeneration

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type sourceEvidenceSession struct {
	verifyModel          func(*brokercontracts.ModelEvidenceResult) error
	port                 brokercontracts.WorkflowDispatchPort
	invocationID         string
	selection            brokercontracts.BoundModelSelection
	selectionReadFailure bool
	repositoryScope      brokercontracts.EvidenceScope
	allocate             func() (brokercontracts.EvidenceExchange, error)
	used                 map[string]struct{}
}

// RunSourceGenerationOwner handles one admitted source generation call. Only
// the gateway assigns evidence exchanges and authorizes reply publication.
func RunSourceGenerationOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort, allocate func() (brokercontracts.EvidenceExchange, error)) error {
	return runSourceOwner(ctx, port, allocate, prepareSourceInput)
}

func runSourceOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort, allocate func() (brokercontracts.EvidenceExchange, error), prepare sourceInputProvider) error {
	if ctx == nil || port.Staged == nil || allocate == nil {
		return errors.New("UC05 source generation owner is not configured")
	}
	dispatch, err := receiveSourceValue(ctx, port.Dispatch, "workflow dispatch")
	if err != nil {
		return err
	}
	if err := validateSourceDispatch(dispatch); err != nil {
		return err
	}
	request, err := sourceGenerationRequest(dispatch)
	if err != nil {
		return err
	}
	session := newSourceEvidenceSession(port, dispatch, allocate)
	input, err := prepare(ctx, &session, dispatch, request)
	if err != nil {
		return err
	}
	reply, err := runSourceGeneration(ctx, input)
	if err != nil {
		return err
	}
	return stageSourceReply(ctx, port.Staged, dispatch, reply)
}
