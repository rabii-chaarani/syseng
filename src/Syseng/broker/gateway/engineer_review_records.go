package gateway

import (
	"context"
	"errors"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ReadEngineerReviewDesign obtains the authenticated engineer's project ledger
// over the same serialized Records connection used by Planning.
func (gateway *OperationGateway) ReadEngineerReviewDesign(ctx context.Context, caller contracts.AuthenticatedCaller) (*brokercontracts.UC01ReviewLedger, error) {
	if gateway == nil || ctx == nil {
		return nil, errors.New("review design read requires a gateway and context")
	}
	if caller.Role != contracts.CallerRoleEngineer || strings.TrimSpace(caller.PrincipalId) == "" || strings.TrimSpace(caller.ProjectId) == "" {
		return nil, errors.New("review design read requires an authenticated engineer")
	}
	if err := gateway.acquireAdmission(ctx); err != nil {
		return nil, err
	}
	defer gateway.releaseAdmission()
	result, _, err := gateway.readRecords(ctx, &brokercontracts.RecordSelection{Caller: caller})
	if err != nil {
		return nil, err
	}
	if result == nil || result.Blocker != nil {
		return nil, errors.New("review design records are unavailable")
	}
	return result.Design, nil
}
