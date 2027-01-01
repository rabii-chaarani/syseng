package projectRecords

import (
	"context"
	"database/sql"
	"sync"

	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const currentAttemptPolicyRecord = "attempt-policy-current"
const currentAttemptPolicyInitializedRecord = "attempt-policy-initialized"

// CurrentAttemptPolicyConfig is trusted broker startup configuration for one
// authorized agent, operation, and active workflow policy revision.
type CurrentAttemptPolicyConfig struct {
	Caller         sysengcontracts.AuthenticatedCaller
	Operation      string
	PolicyRevision string
	Workflow       string
	Step           string
	RequiredTool   string
	RequiredStep   string
	StepPermits    bool
}

// PolicyStore owns the single SQLite pool used by ProjectRecords and its
// current-policy fence.
type PolicyStore struct {
	workspacePolicies []CurrentAttemptPolicyConfig
	head              func(context.Context, *sql.Tx, bool) error
	mu                sync.RWMutex
	db                *sql.DB
	authorized        map[attemptPolicyScope]struct{}
	live              bool
	running           bool
}

type attemptPolicyScope struct {
	project, principal, role, operation string
}

func (s *PolicyStore) checkHead(ctx context.Context, tx *sql.Tx, advance bool) error {
	if s.head != nil {
		return s.head(ctx, tx, advance)
	}
	return nil
}
