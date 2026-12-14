package gateway

import (
	"context"
	"crypto/rand"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
)

func freshFirstExchange(invocation string) bc.EvidenceExchange {
	return bc.EvidenceExchange{InvocationId: invocation, RequestId: rand.Text()}
}

func (r *firstRun) Interview() owner.FirstNeedsOrderObservations { return r.interview }

func (r *firstRun) verified(ctx context.Context, purpose string, x bc.EvidenceExchange, use func(FirstUseGrant) error) error {
	req := FirstUseRequest{Interview: r.interview, Purpose: purpose, Exchange: x, Reference: r.reference}
	entered := false
	result := errFirstUse
	err := r.Authority.WithVerified(ctx, req, func(g FirstUseGrant) error {
		if entered || ctx.Err() != nil || r.authority.lifetime.Err() != nil || !r.validGrant(req, g) {
			result = errFirstUse
			return errFirstUse
		}
		entered = true
		result = use(g)
		return result
	})
	if err != nil || result != nil {
		return errFirstUse
	}
	return nil
}
