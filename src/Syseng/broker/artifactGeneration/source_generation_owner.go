package artifactgeneration

import (
	"context"
	"errors"
	"os"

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
	return runSourceOwner(ctx, port, allocate, false)
}

// RunContractOwner accepts only a dedicated generation connection backed by
// the broker's declaration-only provider. Ordinary source evidence is ineligible.
func RunContractOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort, allocate func() (brokercontracts.EvidenceExchange, error)) error {
	if os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") != "1" {
		return errors.New("contract setup disabled")
	}
	return runSourceOwner(ctx, port, allocate, true)
}

func runSourceOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort, allocate func() (brokercontracts.EvidenceExchange, error), contractsOnly bool) error {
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
	prepare := session.prepare
	if contractsOnly {
		if err := checkContractSelection(dispatch, request.Model); err != nil {
			return err
		}
		prepare = session.prepareContracts
	}
	input, err := prepare(ctx, request.TargetLanguage)
	if err != nil {
		return err
	}
	reply, err := runSourceGeneration(ctx, input)
	if err != nil {
		return err
	}
	return stageSourceReply(ctx, port.Staged, dispatch, reply)
}
