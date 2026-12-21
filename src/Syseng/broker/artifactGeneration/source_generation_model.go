package artifactgeneration

import (
	"context"
	"errors"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (session *sourceEvidenceSession) readModel(ctx context.Context) ([]brokercontracts.SourceGenerationUnit, bool, error) {
	if session.selectionReadFailure {
		return nil, false, nil
	}
	if session.port.ModelRequest == nil || session.port.ModelEvidence == nil {
		return nil, false, errors.New("UC05 model evidence port is missing")
	}
	selection := session.selection
	exchange, err := session.nextExchange()
	if err != nil {
		return nil, false, err
	}
	submitted := exchange
	call := &brokercontracts.ModelEvidenceCall{
		Scope: selection.Scope, Exchange: &submitted, ModelEntry: selection.ModelEntry,
		Operation: brokercontracts.ModelEvidenceOperationInspectSourceGeneration,
	}
	if err := sendArtifactValue(ctx, session.port.ModelRequest, call, "UC05 model request"); err != nil {
		return nil, false, err
	}
	observed, err := receiveSourceValue(ctx, session.port.ModelEvidence, "model evidence")
	if err != nil {
		return nil, false, err
	}
	if session.verifyModel != nil {
		if err := session.verifyModel(observed); err != nil {
			return nil, false, err
		}
	}
	return boundSourceFacts(selection, exchange, observed)
}
