package broker_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
	_ "modernc.org/sqlite"
)

func TestWithGovernedRecordsUsesSQLiteBackedGatewayConnection(t *testing.T) {
	for _, test := range []struct {
		name          string
		policyProject string
		wantTool      bool
		wantDecision  string
	}{
		{name: "stored policy", policyProject: "project-1", wantTool: true, wantDecision: "passed"},
		{name: "missing policy", wantDecision: "applicable approved workflow unresolved"},
		{name: "out of project policy", policyProject: "project-2", wantDecision: "applicable approved workflow unresolved"},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "project-records.sqlite")
			request := governedRequest()
			attempt := governedAttempt(t, request)
			if test.policyProject != "" {
				seedGovernedPolicy(t, path, test.policyProject, attempt)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			var checkedTools []string
			err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, gateway *operationgateway.OperationGateway) error {
				gateway.BindAgentCall = bindGovernedCall
				gateway.ToolAvailable = func(_ context.Context, tool string) (bool, error) {
					checkedTools = append(checkedTools, tool)
					return tool == "syseng", nil
				}
				return handleGovernedAttempt(ctx, gateway, attempt, request, test.wantDecision)
			})
			if err != nil {
				t.Fatalf("WithGovernedRecords: %v", err)
			}
			if got, want := len(checkedTools) != 0, test.wantTool; got != want {
				t.Fatalf("tool check occurred = %t, want %t (tools %v)", got, want, checkedTools)
			}
			if test.wantTool && (len(checkedTools) != 1 || checkedTools[0] != "syseng") {
				t.Fatalf("checked tools = %v, want [syseng]", checkedTools)
			}
		})
	}
}

func TestWithGovernedRecordsReturnsProviderInitializationError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	request := governedRequest()
	attempt := governedAttempt(t, request)
	err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "missing", "records.sqlite"), func(ctx context.Context, gateway *operationgateway.OperationGateway) error {
		gateway.BindAgentCall = bindGovernedCall
		return handleGovernedAttempt(ctx, gateway, attempt, request, "")
	})
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("provider initialization error = %v, want the SQLite initialization failure", err)
	}
}

func TestWithGovernedRecordsPropagatesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	done := make(chan error, 1)
	path := filepath.Join(t.TempDir(), "records.sqlite")
	go func() {
		done <- broker.WithGovernedRecords(ctx, path, func(ctx context.Context, _ *operationgateway.OperationGateway) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		})
	}()

	select {
	case <-started:
		cancel()
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("operation did not start")
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("WithGovernedRecords error = %v, want context canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("governed records operation did not stop after cancellation")
	}
}

func TestWithGovernedRecordsWaitsForProviderInitialization(t *testing.T) {
	t.Run("startup failure does not start operation", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing", "records.sqlite")
		called := false
		err := broker.WithGovernedRecords(t.Context(), path, func(context.Context, *operationgateway.OperationGateway) error {
			called = true
			return nil
		})
		if called || err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("invalid provider startup called operation=%t, error=%v", called, err)
		}
	})

	t.Run("operation sees initialized schema", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "records.sqlite")
		err := broker.WithGovernedRecords(t.Context(), path, func(ctx context.Context, _ *operationgateway.OperationGateway) error {
			db, err := sql.Open("sqlite", path)
			if err != nil {
				return err
			}
			defer db.Close()
			var count int
			err = db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_schema
				WHERE name IN ('project_records', 'project_records_planning_id')`).Scan(&count)
			if err != nil {
				return err
			}
			if count != 2 {
				return fmt.Errorf("operation saw %d initialized schema objects, want 2", count)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func handleGovernedAttempt(
	ctx context.Context,
	gateway *operationgateway.OperationGateway,
	attempt contracts.AgentAttempt,
	request contracts.AgentCall,
	wantDecision string,
) error {
	observations := make(chan contracts.AgentAttempt, 1)
	observations <- attempt
	reports := make(chan contracts.AttemptReport, 1)
	host := contracts.HostObservationPort{Observed: observations, Report: reports}
	effects := modelvalue.List[gatewaycontracts.ProposedEffect]{
		{Current: gatewaycontracts.AttemptConditions{
			AttemptId: attempt.AttemptId, Operation: attempt.Operation,
			Workflow: "approved-workflow", Step: "draft", Route: attempt.ActualRoute,
			RequiredTool: "syseng", RequiredStep: "review", ToolAvailable: true, StepPermits: true,
		}, IndependentRulesPermit: true},
	}
	if err := gateway.HandleAttempt(ctx, host, contracts.AgentDispatch{Attempt: attempt, Request: request}, effects); err != nil {
		return err
	}
	select {
	case report := <-reports:
		if report.AttemptId != attempt.AttemptId || report.Decision != wantDecision {
			return fmt.Errorf("gateway report = %#v, want decision %q", report, wantDecision)
		}
		if wantDecision == "passed" && (len(report.EffectOutcomes) != 1 || report.EffectOutcomes[0] != "effect produced") {
			return fmt.Errorf("gateway effect outcomes = %v, want one produced effect", report.EffectOutcomes)
		}
		if wantDecision != "passed" && len(report.EffectOutcomes) != 0 {
			return fmt.Errorf("denied gateway attempt produced effects: %v", report.EffectOutcomes)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func seedGovernedPolicy(t *testing.T, path, projectID string, attempt contracts.AgentAttempt) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE project_records (
		project_id TEXT NOT NULL, principal_id TEXT NOT NULL, role TEXT NOT NULL,
		record_type TEXT NOT NULL, record_key TEXT NOT NULL, payload BLOB NOT NULL,
		PRIMARY KEY (project_id, principal_id, role, record_type, record_key)
	)`)
	if err == nil {
		var payload bytes.Buffer
		policy := brokercontracts.StoredAttemptPolicy{
			ProjectId: projectID, AttemptId: attempt.AttemptId, Operation: attempt.Operation,
			PolicyRevision: "policy-1", Workflow: "approved-workflow", Step: "draft",
			RequiredTool: "syseng", RequiredStep: "review", StepPermits: true,
		}
		err = gob.NewEncoder(&payload).Encode(policy)
		if err == nil {
			_, err = db.Exec(`INSERT INTO project_records
				(project_id, principal_id, role, record_type, record_key, payload)
				VALUES (?, ?, ?, 'attempt-policy', ?, ?)`, projectID, attempt.Caller.PrincipalId, string(attempt.Caller.Role), attempt.AttemptId, payload.Bytes())
		}
	}
	closeErr := db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func governedRequest() contracts.AgentCall {
	return contracts.ValidateDrafts{ExaminationId: "exam-1", Drafts: modelvalue.Nonempty[string]{"model/system_model.sysml"}}
}

func governedAttempt(t *testing.T, request contracts.AgentCall) contracts.AgentAttempt {
	t.Helper()
	operation, fingerprint, err := bindGovernedCall(request)
	if err != nil {
		t.Fatal(err)
	}
	return contracts.AgentAttempt{
		Caller:    contracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-1", Role: contracts.CallerRoleAgent},
		ProfileId: "claude-code", AttemptId: "attempt-1", Operation: operation, ActualRoute: "syseng",
		RequestFingerprint: &fingerprint,
	}
}

func bindGovernedCall(call contracts.AgentCall) (string, string, error) {
	if _, ok := call.(contracts.ValidateDrafts); !ok {
		return "", "", fmt.Errorf("unexpected agent call %T", call)
	}
	data, err := json.Marshal(call)
	if err != nil {
		return "", "", err
	}
	return "syseng_validate_drafts", fmt.Sprintf("%x", sha256.Sum256(data)), nil
}
