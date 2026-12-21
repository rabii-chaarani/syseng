package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const planningPinRecord = "planning-accepted-pin"

type acceptedPinKey struct{}
type acceptedPin struct {
	Revision string
	Pin      string
}

// CommitPlanningInput binds the owner's original revision pin to the same
// transaction that accepts the request, including the pre-checkpoint window.
func (s *PolicyStore) CommitPlanningInput(ctx context.Context, u *bc.ProjectRecordUpdate, pin string) (*bc.StoreReceipt, error) {
	if s == nil || u == nil || u.Planning == nil || u.PlanningSave != nil || !bc.PlanningAdmissionEnabled() {
		return nil, errors.New("missing planning input")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || !s.live {
		return nil, errors.New("planning records unavailable")
	}
	return commitUpdate(context.WithValue(ctx, acceptedPinKey{}, pin), s.db, u)
}

func retainPlanningPin(ctx context.Context, tx *sql.Tx, c api.AuthenticatedCaller, record *bc.RequestEvidence) error {
	pin, present := ctx.Value(acceptedPinKey{}).(string)
	bound, err := readRecord[acceptedPin](ctx, tx, c.ProjectId, c.PrincipalId, string(c.Role), planningPinRecord, record.RequestId)
	if err != nil {
		return err
	}
	if bound != nil {
		if !present || bound.Pin != pin || bound.Revision != record.ModelRevision {
			return errors.New("planning pin changed")
		}
		return nil
	}
	if !present || pin == "" && record.Closed {
		return nil
	}
	if pin == "" {
		return errors.New("planning request lacks a pin")
	}
	return insertRecordTx(ctx, tx, c, planningPinRecord, record.RequestId, &acceptedPin{Revision: record.ModelRevision, Pin: pin})
}

func readAcceptedPin(ctx context.Context, tx *sql.Tx, c api.AuthenticatedCaller, record *bc.RequestEvidence) (*string, error) {
	bound, err := readRecord[acceptedPin](ctx, tx, c.ProjectId, c.PrincipalId, string(c.Role), planningPinRecord, record.RequestId)
	if err != nil || bound == nil {
		return nil, err
	}
	if bound.Pin == "" || bound.Revision != record.ModelRevision {
		return nil, errors.New("stored planning pin mismatch")
	}
	return &bound.Pin, nil
}
