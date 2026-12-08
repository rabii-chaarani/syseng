package artifactgeneration

import (
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (session *sourceEvidenceSession) nextExchange() (brokercontracts.EvidenceExchange, error) {
	if session.invocationID == "" {
		return brokercontracts.EvidenceExchange{}, errors.New("UC05 missing admitted invocation")
	}
	exchange, err := session.allocate()
	if err != nil {
		return brokercontracts.EvidenceExchange{}, err
	}
	if exchange.InvocationId != session.invocationID || exchange.RequestId == "" {
		return brokercontracts.EvidenceExchange{}, errors.New("UC05 exchange does not belong to this invocation")
	}
	if _, used := session.used[exchange.RequestId]; used {
		return brokercontracts.EvidenceExchange{}, errors.New("UC05 evidence exchange was already used")
	}
	session.used[exchange.RequestId] = struct{}{}
	return exchange, nil
}

func newSourceEvidenceSession(port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch,
	allocate func() (brokercontracts.EvidenceExchange, error)) sourceEvidenceSession {
	session := sourceEvidenceSession{
		port: port, invocationID: dispatch.InvocationId,
		selectionReadFailure: dispatch.SourceGenerationSelectionReadFailure != nil,
		allocate:             allocate, used: make(map[string]struct{}),
	}
	if dispatch.ModelEvidenceSelection != nil {
		session.selection = *dispatch.ModelEvidenceSelection
	}
	if dispatch.RepositoryEvidenceScope != nil {
		session.repositoryScope = *dispatch.RepositoryEvidenceScope
	}
	return session
}
