package projectRecords_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/gob"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	projectRecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	_ "modernc.org/sqlite"
)

const attemptPolicyRecord = "attempt-policy"

type attemptPolicyFixtureRow struct {
	projectID   string
	principalID string
	role        string
	key         string
	payload     []byte
}

func TestStoredAttemptPolicyReadIsScoped(t *testing.T) {
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "attempt-1", Operation: "Build"}
	policy := brokercontracts.StoredAttemptPolicy{
		ProjectId: caller.ProjectId, AttemptId: attempt.AttemptId, Operation: attempt.Operation,
		PolicyRevision: "policy-revision-7", Workflow: "BuildWorkflow", Step: "compile",
		RequiredTool: "go", RequiredStep: "compile", StepPermits: false,
	}

	validRow := func(scope sysengcontracts.AuthenticatedCaller, key string, value brokercontracts.StoredAttemptPolicy) *attemptPolicyFixtureRow {
		return &attemptPolicyFixtureRow{
			projectID: scope.ProjectId, principalID: scope.PrincipalId, role: string(scope.Role),
			key: key, payload: encodeAttemptPolicy(t, value),
		}
	}

	t.Run("returns the exact stored policy", func(t *testing.T) {
		result := selectAttemptPolicy(t, caller, attempt, validRow(caller, attempt.AttemptId, policy))
		if result.Policy == nil || !reflect.DeepEqual(*result.Policy, policy) {
			t.Fatalf("policy = %+v, want exact stored policy %+v", result.Policy, policy)
		}
		if result.Blocker != nil {
			t.Fatalf("blocker = %q, want none", *result.Blocker)
		}
	})

	otherProject := caller
	otherProject.ProjectId = "project-2"
	otherPrincipal := caller
	otherPrincipal.PrincipalId = "agent-2"
	otherRole := caller
	otherRole.Role = sysengcontracts.CallerRoleEngineer
	otherAttempt := policy
	otherAttempt.AttemptId = "attempt-2"
	otherOperation := policy
	otherOperation.Operation = "Review"
	incomplete := policy
	incomplete.PolicyRevision = ""

	for _, tc := range []struct {
		name    string
		row     *attemptPolicyFixtureRow
		caller  sysengcontracts.AuthenticatedCaller
		attempt sysengcontracts.AgentAttempt
	}{
		{name: "missing row", caller: caller, attempt: attempt},
		{name: "different project", caller: caller, attempt: attempt, row: validRow(otherProject, attempt.AttemptId, func() brokercontracts.StoredAttemptPolicy {
			p := policy
			p.ProjectId = otherProject.ProjectId
			return p
		}())},
		{name: "different principal", caller: caller, attempt: attempt, row: validRow(otherPrincipal, attempt.AttemptId, policy)},
		{name: "different role", caller: caller, attempt: attempt, row: validRow(otherRole, attempt.AttemptId, policy)},
		{name: "different attempt", caller: caller, attempt: attempt, row: validRow(caller, "attempt-2", otherAttempt)},
		{name: "different operation", caller: caller, attempt: attempt, row: validRow(caller, attempt.AttemptId, otherOperation)},
		{name: "invalid payload", caller: caller, attempt: attempt, row: &attemptPolicyFixtureRow{projectID: caller.ProjectId, principalID: caller.PrincipalId, role: string(caller.Role), key: attempt.AttemptId, payload: []byte("invalid gob")}},
		{name: "incomplete policy", caller: caller, attempt: attempt, row: validRow(caller, attempt.AttemptId, incomplete)},
		{name: "attempt caller mismatch", caller: caller, attempt: func() sysengcontracts.AgentAttempt { a := attempt; a.Caller = otherPrincipal; return a }(), row: validRow(caller, attempt.AttemptId, policy)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := selectAttemptPolicy(t, tc.caller, tc.attempt, tc.row)
			if result.Policy != nil {
				t.Fatalf("out-of-scope or invalid policy returned: %+v", result.Policy)
			}
			if result.Blocker == nil {
				t.Fatal("blocker = nil, want a scoped blocker")
			}
			want := "No stored workflow policy is available for this attempt."
			if tc.name == "attempt caller mismatch" {
				want = "The caller is not authorized for this project record."
			}
			if *result.Blocker != want {
				t.Fatalf("blocker = %q, want %q", *result.Blocker, want)
			}
		})
	}
}

func TestUnknownNativeAttemptWithoutCurrentPolicyIsBlocked(t *testing.T) {
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: "syseng_validate_drafts"}
	peer, stop := startProjectRecords(t, filepath.Join(t.TempDir(), "project-records.sqlite"))
	defer stop()

	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, Attempt: &attempt})
	result := receive(t, peer.Records)
	if result.Policy != nil {
		t.Fatalf("unknown native attempt returned policy %+v", result.Policy)
	}
	if result.Blocker == nil || *result.Blocker != "No stored workflow policy is available for this attempt." {
		t.Fatalf("unknown native attempt blocker = %v, want missing-current-policy blocker", result.Blocker)
	}
}

func TestProvisionedCurrentPolicyUsesNativeAttemptID(t *testing.T) {
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := projectRecords.CurrentAttemptPolicyConfig{
		Caller: caller, Operation: "syseng_validate_drafts", PolicyRevision: "policy-revision-7",
		Workflow: "BuildWorkflow", Step: "compile", RequiredTool: "go", RequiredStep: "review", StepPermits: true,
	}
	peer, stop := startProjectRecordsWithPolicies(t, filepath.Join(t.TempDir(), "project-records.sqlite"), []projectRecords.CurrentAttemptPolicyConfig{config})
	defer stop()
	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: config.Operation}
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, Attempt: &attempt})
	result := receive(t, peer.Records)
	want := brokercontracts.StoredAttemptPolicy{
		ProjectId: caller.ProjectId, AttemptId: attempt.AttemptId, Operation: config.Operation,
		PolicyRevision: config.PolicyRevision, Workflow: config.Workflow, Step: config.Step,
		RequiredTool: config.RequiredTool, RequiredStep: config.RequiredStep, StepPermits: config.StepPermits,
	}
	if result.Policy == nil || !reflect.DeepEqual(*result.Policy, want) {
		t.Fatalf("policy = %+v, want current policy bound to the native attempt %+v", result.Policy, want)
	}
	if result.Blocker != nil {
		t.Fatalf("blocker = %q, want none", *result.Blocker)
	}
}

func TestCurrentPolicyWriterUpdatesAndRevokesScopedRevision(t *testing.T) {
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := currentPolicyConfig(caller, "policy-revision-7")
	store, err := projectRecords.OpenPolicyStore(context.Background(), filepath.Join(t.TempDir(), "project-records.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close ProjectRecords policy store: %v", err)
		}
	})
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	peer, stop := startProjectRecordsWithStore(t, store)
	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: config.Operation}
	read := func() *brokercontracts.ProjectRecordsResult {
		send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, Attempt: &attempt})
		return receive(t, peer.Records)
	}
	if result := read(); result.Policy == nil || result.Policy.PolicyRevision != config.PolicyRevision || result.Policy.AttemptId != attempt.AttemptId {
		t.Fatalf("initial policy = %+v, want revision %s bound to attempt %s", result.Policy, config.PolicyRevision, attempt.AttemptId)
	}
	otherPrincipal := caller
	otherPrincipal.PrincipalId = "agent-2"
	wrongAttempt := attempt
	wrongAttempt.Caller = otherPrincipal
	if found, policy, err := readCurrentPolicy(t, store, wrongAttempt); err != nil || found || policy != nil {
		t.Fatalf("wrong-principal policy = (%+v, found=%t, err=%v), want no policy", policy, found, err)
	}

	updated := config
	updated.PolicyRevision = "policy-revision-8"
	updated.StepPermits = false
	if err := store.UpdateCurrentPolicy(context.Background(), updated); err != nil {
		t.Fatal(err)
	}
	if result := read(); result.Policy == nil || result.Policy.PolicyRevision != updated.PolicyRevision || result.Policy.StepPermits || result.Policy.AttemptId != attempt.AttemptId {
		t.Fatalf("updated policy = %+v, want committed revision %s bound to attempt %s", result.Policy, updated.PolicyRevision, attempt.AttemptId)
	}

	wrongScope := updated
	wrongScope.Caller.PrincipalId = "agent-2"
	if err := store.UpdateCurrentPolicy(context.Background(), wrongScope); err == nil {
		t.Fatal("writer accepted a policy update outside the provisioned principal scope")
	}
	if err := store.RevokeCurrentPolicy(context.Background(), caller, config.Operation); err != nil {
		t.Fatal(err)
	}
	if result := read(); result.Policy != nil || result.Blocker == nil {
		t.Fatalf("revoked policy result = %+v, want blocker and no policy", result)
	}
	stop()
}

func TestCurrentPolicyFenceSerializesSecondHandleWriter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := currentPolicyConfig(caller, "policy-revision-7")
	store, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close ProjectRecords policy store: %v", err)
		}
	})
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	writer, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Errorf("close second ProjectRecords policy store: %v", err)
		}
	})
	if err := writer.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}

	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: config.Operation}
	entered, release, fenceDone := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		found, err := store.WithCurrentPolicy(context.Background(), attempt, func(_ context.Context, policy brokercontracts.StoredAttemptPolicy) error {
			if policy.AttemptId != attempt.AttemptId {
				return errors.New("policy was not bound to the actual attempt ID")
			}
			close(entered)
			<-release
			return nil
		})
		if err == nil && !found {
			err = errors.New("fenced policy was not found")
		}
		fenceDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(exchangeTimeout):
		close(release)
		t.Fatal("policy fence did not enter callback")
	}

	updated := config
	updated.PolicyRevision = "policy-revision-8"
	writeDone := make(chan error, 1)
	writeCtx, cancelWrite := context.WithTimeout(context.Background(), exchangeTimeout)
	defer cancelWrite()
	go func() { writeDone <- writer.UpdateCurrentPolicy(writeCtx, updated) }()
	writerReturned := false
	var writeErr error
	select {
	case writeErr = <-writeDone:
		writerReturned = true
		if writeErr == nil {
			close(release)
			t.Fatal("second SQLite handle committed a revision while the policy fence was held")
		}
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-fenceDone; err != nil {
		t.Fatal(err)
	}
	if !writerReturned {
		select {
		case writeErr = <-writeDone:
		case <-time.After(exchangeTimeout):
			t.Fatal("second-handle writer did not finish after fence release")
		}
	}
	if writeErr != nil {
		if err := writer.UpdateCurrentPolicy(context.Background(), updated); err != nil {
			t.Fatalf("commit revision after fence release: %v (first write: %v)", err, writeErr)
		}
	}
	found, got, err := readCurrentPolicy(t, store, attempt)
	if err != nil || !found || got == nil || got.PolicyRevision != updated.PolicyRevision {
		t.Fatalf("policy after writer commit = (%+v, found=%t, err=%v), want revision %s", got, found, err, updated.PolicyRevision)
	}
}

func TestCurrentPolicyFenceCancellationReleasesReservedConnection(t *testing.T) {
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := currentPolicyConfig(caller, "policy-revision-7")
	store, err := projectRecords.OpenPolicyStore(context.Background(), filepath.Join(t.TempDir(), "project-records.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close ProjectRecords policy store: %v", err)
		}
	})
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: config.Operation}
	ctx, cancel := context.WithCancel(context.Background())
	entered, done := make(chan struct{}), make(chan error, 1)
	go func() {
		_, err := store.WithCurrentPolicy(ctx, attempt, func(ctx context.Context, _ brokercontracts.StoredAttemptPolicy) error {
			close(entered)
			<-ctx.Done()
			return ctx.Err()
		})
		done <- err
	}()
	select {
	case <-entered:
	case <-time.After(exchangeTimeout):
		cancel()
		t.Fatal("policy fence did not enter callback")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled policy fence error = %v, want context cancellation", err)
		}
	case <-time.After(exchangeTimeout):
		t.Fatal("cancelled policy fence retained its transaction")
	}
	found, got, err := readCurrentPolicy(t, store, attempt)
	if err != nil || !found || got == nil || got.AttemptId != attempt.AttemptId {
		t.Fatalf("policy after cancellation cleanup = (%+v, found=%t, err=%v), want a bound policy", got, found, err)
	}
}

func TestLivePolicyDoesNotFallBackToLegacyAttemptRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: "syseng_validate_drafts"}
	legacyPolicy := brokercontracts.StoredAttemptPolicy{
		ProjectId: caller.ProjectId, AttemptId: attempt.AttemptId, Operation: attempt.Operation,
		PolicyRevision: "legacy-revision", Workflow: "LegacyWorkflow", Step: "compile",
		RequiredTool: "go", RequiredStep: "review", StepPermits: true,
	}
	// Seed only the legacy exact-ID control; the live policy path is provisioned through the typed startup API.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE project_records (
		project_id TEXT NOT NULL, principal_id TEXT NOT NULL, role TEXT NOT NULL,
		record_type TEXT NOT NULL, record_key TEXT NOT NULL, payload BLOB NOT NULL,
		PRIMARY KEY (project_id,principal_id,role,record_type,record_key)
	)`)
	if err == nil {
		_, err = db.Exec(`INSERT INTO project_records
			(project_id,principal_id,role,record_type,record_key,payload) VALUES(?,?,?,?,?,?)`,
			caller.ProjectId, caller.PrincipalId, string(caller.Role), attemptPolicyRecord, attempt.AttemptId, encodeAttemptPolicy(t, legacyPolicy))
	}
	closeErr := db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	peer, stop := startProjectRecordsWithPolicies(t, path, []projectRecords.CurrentAttemptPolicyConfig{})
	defer stop()
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, Attempt: &attempt})
	result := receive(t, peer.Records)
	if result.Policy != nil || result.Blocker == nil {
		t.Fatalf("live policy lookup fell back to legacy row: %+v", result)
	}
}

func TestMalformedCurrentPolicyBlocksLiveRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := currentPolicyConfig(caller, "policy-revision-7")
	store, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close ProjectRecords policy store: %v", err)
		}
	})
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}

	// Corrupt only the typed startup record to exercise the unreadable-store branch.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`UPDATE project_records SET payload=?
		WHERE project_id=? AND principal_id=? AND role=? AND record_type='attempt-policy-current' AND record_key=?`,
		[]byte("invalid gob"), caller.ProjectId, caller.PrincipalId, string(caller.Role), config.Operation)
	closeErr := db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}

	peer, stop := startProjectRecordsWithStore(t, store)
	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: config.Operation}
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, Attempt: &attempt})
	result := receive(t, peer.Records)
	if result.Policy != nil || result.Blocker == nil || *result.Blocker != "No stored workflow policy is available for this attempt." {
		t.Fatalf("malformed current policy result = %+v, want a blocker without policy", result)
	}
	stop()
}

func TestPolicyStoreRejectsInvalidAndAmbiguousStartupConfig(t *testing.T) {
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := currentPolicyConfig(caller, "policy-revision-7")
	store, err := projectRecords.OpenPolicyStore(context.Background(), filepath.Join(t.TempDir(), "project-records.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	wrongRole := config
	wrongRole.Caller.Role = sysengcontracts.CallerRoleEngineer
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{wrongRole}); err == nil {
		t.Fatal("startup accepted an engineer principal as a live agent policy")
	}
	incomplete := config
	incomplete.RequiredStep = ""
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{incomplete}); err == nil {
		t.Fatal("startup accepted an incomplete current policy")
	}
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config, config}); err == nil {
		t.Fatal("startup accepted duplicate current policies for one operation scope")
	}
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	wrongScope := config
	wrongScope.Caller.PrincipalId = "agent-2"
	if err := store.UpdateCurrentPolicy(context.Background(), wrongScope); err == nil {
		t.Fatal("writer accepted a revision outside the provisioned principal scope")
	}
}

func currentPolicyConfig(caller sysengcontracts.AuthenticatedCaller, revision string) projectRecords.CurrentAttemptPolicyConfig {
	return projectRecords.CurrentAttemptPolicyConfig{
		Caller: caller, Operation: "syseng_validate_drafts", PolicyRevision: revision,
		Workflow: "BuildWorkflow", Step: "compile", RequiredTool: "go", RequiredStep: "review", StepPermits: true,
	}
}

func readCurrentPolicy(t *testing.T, store *projectRecords.PolicyStore, attempt sysengcontracts.AgentAttempt) (bool, *brokercontracts.StoredAttemptPolicy, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), exchangeTimeout)
	defer cancel()
	var policy *brokercontracts.StoredAttemptPolicy
	found, err := store.WithCurrentPolicy(ctx, attempt, func(_ context.Context, current brokercontracts.StoredAttemptPolicy) error {
		policy = &current
		return nil
	})
	return found, policy, err
}

func startProjectRecordsWithStore(t *testing.T, store *projectRecords.PolicyStore) (brokercontracts.ProjectRecordsPortPeer, func()) {
	t.Helper()
	access, peer := projectRecordsPorts()
	ctx, cancel := context.WithCancel(context.Background())
	ready, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- store.RunWithReadiness(ctx, access, ready) }()
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("ProjectRecords.RunWithReadiness: %v", err)
			}
		case <-time.After(exchangeTimeout):
			t.Error("ProjectRecords.RunWithReadiness did not stop after cancellation")
		}
	}
	t.Cleanup(stop)
	timer := time.NewTimer(exchangeTimeout)
	defer timer.Stop()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("ProjectRecords.RunWithReadiness: %v", err)
	case <-timer.C:
		t.Fatal("ProjectRecords.RunWithReadiness did not become ready")
	}
	return peer, stop
}

func startProjectRecordsWithPolicies(t *testing.T, path string, policies []projectRecords.CurrentAttemptPolicyConfig) (brokercontracts.ProjectRecordsPortPeer, func()) {
	t.Helper()
	access, peer := projectRecordsPorts()
	ctx, cancel := context.WithCancel(context.Background())
	ready, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- projectRecords.RunWithPolicyReadiness(ctx, path, access, ready, policies) }()
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("ProjectRecords.RunWithPolicyReadiness: %v", err)
			}
		case <-time.After(exchangeTimeout):
			t.Error("ProjectRecords.RunWithPolicyReadiness did not stop after cancellation")
		}
	}
	t.Cleanup(stop)
	timer := time.NewTimer(exchangeTimeout)
	defer timer.Stop()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("ProjectRecords.RunWithPolicyReadiness: %v", err)
	case <-timer.C:
		t.Fatal("ProjectRecords.RunWithPolicyReadiness did not become ready")
	}
	return peer, stop
}

func selectAttemptPolicy(t *testing.T, caller sysengcontracts.AuthenticatedCaller, attempt sysengcontracts.AgentAttempt, row *attemptPolicyFixtureRow) *brokercontracts.ProjectRecordsResult {
	t.Helper()
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE project_records (
		project_id TEXT NOT NULL,
		principal_id TEXT NOT NULL,
		role TEXT NOT NULL,
		record_type TEXT NOT NULL,
		record_key TEXT NOT NULL,
		payload BLOB NOT NULL,
		PRIMARY KEY (project_id, principal_id, role, record_type, record_key)
	)`)
	if err == nil && row != nil {
		_, err = db.Exec(`INSERT INTO project_records
			(project_id, principal_id, role, record_type, record_key, payload)
			VALUES (?, ?, ?, ?, ?, ?)`, row.projectID, row.principalID, row.role, attemptPolicyRecord, row.key, row.payload)
	}
	closeErr := db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	peer, stop := startProjectRecords(t, path)
	defer stop()
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, Attempt: &attempt})
	return receive(t, peer.Records)
}

func encodeAttemptPolicy(t *testing.T, policy brokercontracts.StoredAttemptPolicy) []byte {
	t.Helper()
	var payload bytes.Buffer
	if err := gob.NewEncoder(&payload).Encode(policy); err != nil {
		t.Fatal(err)
	}
	return payload.Bytes()
}
