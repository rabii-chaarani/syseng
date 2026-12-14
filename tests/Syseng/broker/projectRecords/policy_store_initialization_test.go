package projectRecords_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	projectRecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	_ "modernc.org/sqlite"
)

func TestInitializeCurrentPoliciesAdoptsHistoricalRuleAndRetainsRevocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project-1", PrincipalId: "agent-1", Role: contracts.CallerRoleAgent}
	seed := currentPolicyConfig(caller, "approved-seed")
	store, err := projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{seed}); err != nil {
		t.Fatal(err)
	}
	updated := seed
	updated.PolicyRevision = "approved-update"
	updated.StepPermits = false
	if err := store.UpdateCurrentPolicy(t.Context(), updated); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	// Model a valid current row written before durable initialization markers
	// existed. The policy itself was created by the trusted ProjectRecords API.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `DELETE FROM project_records
		WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), "attempt-policy-initialized", seed.Operation); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InitializeCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{seed}); err != nil {
		t.Fatal(err)
	}
	attempt := contracts.AgentAttempt{Caller: caller, AttemptId: "native-id", Operation: seed.Operation}
	found, current, err := readCurrentPolicy(t, store, attempt)
	if err != nil || !found || current == nil || current.PolicyRevision != updated.PolicyRevision || current.StepPermits {
		t.Fatalf("initialized policy = (%+v, found=%t, err=%v), want adopted revision %s without reseeding", current, found, err, updated.PolicyRevision)
	}
	if err := store.RevokeCurrentPolicy(t.Context(), caller, seed.Operation); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.InitializeCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{seed}); err != nil {
		t.Fatal(err)
	}
	found, current, err = readCurrentPolicy(t, store, attempt)
	if err != nil || found || current != nil {
		t.Fatalf("revoked policy after reinitialization = (%+v, found=%t, err=%v), want no current rule", current, found, err)
	}
}

func TestInitializeCurrentPoliciesSerializesConcurrentFirstStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project-1", PrincipalId: "agent-1", Role: contracts.CallerRoleAgent}
	first := currentPolicyConfig(caller, "revision-first")
	second := first
	second.PolicyRevision = "revision-second"
	second.StepPermits = false
	storeA, err := projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer storeA.Close()
	storeB, err := projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer storeB.Close()

	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, candidate := range []struct {
		store  *projectRecords.PolicyStore
		config projectRecords.CurrentAttemptPolicyConfig
	}{{storeA, first}, {storeB, second}} {
		wg.Add(1)
		go func(store *projectRecords.PolicyStore, config projectRecords.CurrentAttemptPolicyConfig) {
			defer wg.Done()
			<-start
			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			errs <- store.InitializeCurrentPolicies(ctx, []projectRecords.CurrentAttemptPolicyConfig{config})
		}(candidate.store, candidate.config)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent initialization: %v", err)
		}
	}

	attempt := contracts.AgentAttempt{Caller: caller, AttemptId: "native-id", Operation: first.Operation}
	found, current, err := readCurrentPolicy(t, storeA, attempt)
	if err != nil || !found || current == nil {
		t.Fatalf("current policy = (%+v, found=%t, err=%v), want one initialized rule", current, found, err)
	}
	if current.PolicyRevision != first.PolicyRevision && current.PolicyRevision != second.PolicyRevision {
		t.Fatalf("concurrent initialization produced unexpected revision %q", current.PolicyRevision)
	}
	winner := current.PolicyRevision
	if err := storeA.Close(); err != nil {
		t.Fatal(err)
	}
	if err := storeB.Close(); err != nil {
		t.Fatal(err)
	}

	restarted, err := projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	if err := restarted.InitializeCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{first}); err != nil {
		t.Fatal(err)
	}
	found, current, err = readCurrentPolicy(t, restarted, attempt)
	if err != nil || !found || current == nil || current.PolicyRevision != winner {
		t.Fatalf("policy after stale reconnect = (%+v, found=%t, err=%v), want concurrent winner %s", current, found, err, winner)
	}
}

func TestInitializeCurrentPoliciesRollsBackSeedWhenExistingScopeIsInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project-1", PrincipalId: "agent-1", Role: contracts.CallerRoleAgent}
	seed := currentPolicyConfig(caller, "first-seed")
	invalid := currentPolicyConfig(caller, "existing")
	invalid.Caller.PrincipalId = "agent-2"
	store, err := projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{invalid}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE project_records SET payload=?
		WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`,
		[]byte("invalid current policy"), invalid.Caller.ProjectId, invalid.Caller.PrincipalId,
		string(invalid.Caller.Role), "attempt-policy-current", invalid.Operation); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.InitializeCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{seed, invalid}); err == nil {
		t.Fatal("initializer accepted an invalid existing current policy")
	}
	if err := store.InitializeCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{seed}); err != nil {
		t.Fatalf("first scope was not rolled back with the failed initialization: %v", err)
	}
	attempt := contracts.AgentAttempt{Caller: caller, AttemptId: "native-id", Operation: seed.Operation}
	found, current, err := readCurrentPolicy(t, store, attempt)
	if err != nil || !found || current == nil || current.PolicyRevision != seed.PolicyRevision {
		t.Fatalf("rolled-back seed = (%+v, found=%t, err=%v), want a fresh initialization", current, found, err)
	}
}

func TestInitializeCurrentPoliciesRejectsCanceledAndInvalidConfiguration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project-1", PrincipalId: "agent-1", Role: contracts.CallerRoleAgent}
	config := currentPolicyConfig(caller, "approved-seed")
	store, err := projectRecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := store.InitializeCurrentPolicies(canceled, []projectRecords.CurrentAttemptPolicyConfig{config}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled initialization = %v, want context canceled", err)
	}
	duplicate := config
	if err := store.InitializeCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{config, duplicate}); err == nil {
		t.Fatal("initializer accepted duplicate scopes")
	}
	attempt := contracts.AgentAttempt{Caller: caller, AttemptId: "native-id", Operation: config.Operation}
	found, current, err := readCurrentPolicy(t, store, attempt)
	if err != nil || found || current != nil {
		t.Fatalf("policy after rejected initialization = (%+v, found=%t, err=%v), want no authority", current, found, err)
	}
	if err := store.InitializeCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
}
