package artifactgeneration

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type sourceEvidenceSession struct {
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
	input, err := session.prepare(ctx, request.TargetLanguage)
	if err != nil {
		return err
	}
	reply, err := runSourceGeneration(ctx, input)
	if err != nil {
		return err
	}
	return sendArtifactValue(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}, "UC05 staged result")
}
