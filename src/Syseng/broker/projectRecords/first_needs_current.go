package projectRecords

import (
	"context"
	"database/sql"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func currentFirstNeeds(ctx context.Context, tx *sql.Tx, state firstState, r *bc.UC01FirstNeedsSettlement) *bc.UC01FirstNeedsCurrent {
	k := r.Key
	if r.Outcome != bc.UC01FirstNeedsSettlementKindCommitted || r.CommittedDesignVersion == nil || *r.CommittedDesignVersion == "" {
		return nil
	}
	if k.Base != state.Base || k.ProofId != state.ProofID || k.ProofRevision != state.ProofRevision || k.PolicyRevision != state.PolicyRevision {
		return nil
	}
	v := *r.CommittedDesignVersion
	if !sameFirstRecords(ctx, tx, state, k, v) {
		return nil
	}
	return &bc.UC01FirstNeedsCurrent{Key: k, Base: k.Base, DesignVersion: v, Schedule: k.Schedule}
}
