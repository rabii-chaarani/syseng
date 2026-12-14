package gateway

import (
	"errors"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
)

// ClaimEarlyIntent transfers the witness only for this exact admitted dispatch.
func (g *EngineerEarlySimulation) ClaimEarlyIntent(d ports.WorkflowDispatch) (*engineeradmission.EarlyIntent, error) {
	proof := g.intent.Load()
	if proof == nil || proof.Dispatch() != d || !g.intent.CompareAndSwap(proof, nil) {
		return nil, errors.New("no current early simulation admission for this dispatch")
	}
	return proof, nil
}
