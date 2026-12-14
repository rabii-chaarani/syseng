package projectRecords

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (s *PolicyStore) CreateFirstNeeds(ctx context.Context, a api.AgentAttempt, state firstState, create bc.UC01FirstNeedsCreate, check firstCheck, reserve firstReservation) (*bc.UC01FirstNeedsSettlement, error) {
	key := create.Admission.Key
	if err := validateFirstAdmission(a, state, create.Admission); err != nil {
		return nil, err
	}
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	version := hex.EncodeToString(nonce[:])
	receipt := bc.UC01FirstNeedsSettlement{Key: key, Outcome: bc.UC01FirstNeedsSettlementKindCommitted, CommittedDesignVersion: &version}
	err := s.firstFence(ctx, a, check, func(tx *sql.Tx) error {
		if err := firstVacant(ctx, tx, a.Caller.ProjectId, state); err != nil {
			return err
		}
		if err := reserve.Spend(); err != nil {
			return err
		}
		return commitFirstNeeds(ctx, tx, receipt)
	})
	if err != nil {
		return nil, err
	}
	return &receipt, nil
}
