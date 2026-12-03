package projectRecords_test

import (
	"bytes"
	"database/sql"
	"encoding/gob"
	"path/filepath"
	"reflect"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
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
