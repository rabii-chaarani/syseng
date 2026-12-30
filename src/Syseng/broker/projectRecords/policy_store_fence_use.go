package projectRecords

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"sync"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type currentPolicyFenceKey struct{}

// The callback receives this private scope so persistence shares its reserved
// transaction instead of opening a second connection.
type currentPolicyFence struct {
	store   *PolicyStore
	tx      *sql.Tx
	attempt api.AgentAttempt
	mu      sync.Mutex
	active  bool
	design  string
}

func (f *currentPolicyFence) close() {
	f.mu.Lock()
	f.active = false
	f.mu.Unlock()
}

func currentStandaloneFence(ctx context.Context, store *PolicyStore, attempt api.AgentAttempt, design string) (*currentPolicyFence, func(), error) {
	if ctx == nil || store == nil {
		return nil, nil, errors.New("standalone design requires the current policy fence")
	}
	fence, ok := ctx.Value(currentPolicyFenceKey{}).(*currentPolicyFence)
	if !ok || fence == nil {
		return nil, nil, errors.New("standalone design requires the current policy fence")
	}
	fence.mu.Lock()
	if !fence.active || fence.store != store || fence.tx == nil || !reflect.DeepEqual(fence.attempt, attempt) ||
		attempt.Operation != "syseng_design" || attempt.ProfileId != "installed-codex" || !canonicalPolicyValue(design) {
		fence.mu.Unlock()
		return nil, nil, errors.New("standalone design scope does not match the current policy fence")
	}
	if fence.design != "" && fence.design != design {
		fence.mu.Unlock()
		return nil, nil, errors.New("standalone design scope does not match the current policy fence")
	}
	fence.design = design
	return fence, fence.mu.Unlock, nil
}

func commitCurrentPolicyUse(
	ctx context.Context,
	store *PolicyStore,
	tx *sql.Tx,
	attempt api.AgentAttempt,
	policy *brokercontracts.StoredAttemptPolicy,
	use func(context.Context, brokercontracts.StoredAttemptPolicy) error,
) error {
	policy.AttemptId = attempt.AttemptId
	fencedAttempt := attempt
	if attempt.RequestFingerprint != nil {
		fingerprint := *attempt.RequestFingerprint
		fencedAttempt.RequestFingerprint = &fingerprint
	}
	fence := &currentPolicyFence{store: store, tx: tx, attempt: fencedAttempt, active: true}
	defer fence.close()
	ctx = context.WithValue(ctx, currentPolicyFenceKey{}, fence)
	ctx, work := activeExamination(ctx, store, attempt, tx)
	if err := use(ctx, *policy); err != nil {
		fence.close()
		return err
	}
	fence.close()
	if err := ctx.Err(); err != nil {
		return err
	}
	if work != nil && work.committed {
		return nil
	}
	return tx.Commit()
}
