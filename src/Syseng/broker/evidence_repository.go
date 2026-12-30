package broker

import (
	"context"
	"crypto/rand"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func forwardRepositoryRead(run context.Context, d bc.WorkflowDispatch, uc string, c *bc.RepositoryEvidenceCall, repo bc.RepositoryEvidencePortPeer, peer bc.WorkflowDispatchPortPeer) error {
	if c == nil || d.RepositoryEvidenceScope == nil || c.Scope != *d.RepositoryEvidenceScope || c.UseCaseId != uc {
		return errors.New("unmatched repository request")
	}
	c.Exchange = &bc.EvidenceExchange{InvocationId: d.InvocationId, RequestId: rand.Text()}
	if err := evidenceSend(run, repo.Request, *c); err != nil {
		return err
	}
	select {
	case <-run.Done():
		return run.Err()
	case result, ok := <-repo.Result:
		if !ok {
			return errors.New("repository provider stopped")
		}
		return evidenceSend(run, peer.RepositoryEvidence, &result)
	}
}
