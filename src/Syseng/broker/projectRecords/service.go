package projectRecords

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/gob"
	"errors"
	"slices"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	_ "modernc.org/sqlite"
)

const (
	planningRecord      = "planning"
	planningRules       = "planning-rules"
	designRecord        = "design"
	examinationRecord   = "examination"
	attemptPolicyRecord = "attempt-policy"

	storeReadBlocker     = "Project records could not be read."
	storeWriteBlocker    = "Project record could not be saved."
	invalidCallerBlocker = "The caller is not authorized for this project record."
	invalidUpdateBlocker = "The update must contain exactly one authorized project record."
	attemptPolicyBlocker = "No stored workflow policy is available for this attempt."
)

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func Run(ctx context.Context, sqlitePath string, port brokercontracts.ProjectRecordsPort) error {
	return RunWithReadiness(ctx, sqlitePath, port, nil)
}

// RunWithReadiness closes ready after the records store has been initialized.
// The caller supplies an open channel when it needs to wait for initialization.
func RunWithReadiness(ctx context.Context, sqlitePath string, port brokercontracts.ProjectRecordsPort, ready chan<- struct{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if sqlitePath == "" {
		return errors.New("sqlite path is required")
	}

	db, err := sql.Open("sqlite", sqlitePath)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := initializeProjectRecords(ctx, db); err != nil {
		return err
	}
	return runProjectRecords(ctx, db, nil, port, ready)
}

func initializeProjectRecords(ctx context.Context, db *sql.DB) error {
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, "PRAGMA synchronous = FULL"); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS project_records (
		project_id TEXT NOT NULL,
		principal_id TEXT NOT NULL,
		role TEXT NOT NULL,
		record_type TEXT NOT NULL,
		record_key TEXT NOT NULL,
		payload BLOB NOT NULL,
		PRIMARY KEY (project_id, principal_id, role, record_type, record_key)
	)`); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS project_records_planning_id
		ON project_records (project_id, record_key) WHERE record_type = 'planning'`); err != nil {
		return err
	}
	for _, statement := range []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS project_records_planning_save_fence_id
			ON project_records (project_id, record_key) WHERE record_type = 'planning-save-fence'`,
		`CREATE UNIQUE INDEX IF NOT EXISTS project_records_planning_save_checkpoint_id
			ON project_records (project_id, record_key) WHERE record_type = 'planning-save-checkpoint'`,
		`CREATE UNIQUE INDEX IF NOT EXISTS project_records_planning_save_receipt_id
			ON project_records (project_id, record_key) WHERE record_type = 'planning-save-receipt'`,
		`CREATE UNIQUE INDEX IF NOT EXISTS project_records_planning_save_application_id
			ON project_records (project_id, record_key) WHERE record_type = 'planning-save-application'`,
		`CREATE UNIQUE INDEX IF NOT EXISTS project_records_planning_save_publication_id
			ON project_records (project_id, record_key) WHERE record_type = 'planning-save-publication'`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func runProjectRecords(ctx context.Context, db *sql.DB, policyStore *PolicyStore, port brokercontracts.ProjectRecordsPort, ready chan<- struct{}) error {
	if ready != nil {
		close(ready)
	}

	selection, update := port.Selection, port.Update
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case request, ok := <-selection:
			if !ok {
				selection = nil
				if update == nil {
					return nil
				}
				continue
			}
			result, err := readRecordsForMode(ctx, db, policyStore, request)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				result = blockedRecords(storeReadBlocker)
			}
			if err := send(ctx, port.Records, result); err != nil {
				return err
			}
		case request, ok := <-update:
			if !ok {
				update = nil
				if selection == nil {
					return nil
				}
				continue
			}
			receipt, err := commitUpdate(ctx, db, request)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				receipt = blockedReceipt(storeWriteBlocker)
			}
			if err := send(ctx, port.Commit, receipt); err != nil {
				return err
			}
		}
	}
}

func readRecords(ctx context.Context, db *sql.DB, selection *brokercontracts.RecordSelection) (*brokercontracts.ProjectRecordsResult, error) {
	if invalidFirstRead(selection) {
		return blockedRecords(invalidCallerBlocker), nil
	}
	caller := selection.Caller
	if selection.PlanningRead != nil {
		if selection.RequestId != nil || selection.PlanningSaveRead != nil || selection.ExaminationId != nil || selection.Attempt != nil {
			return blockedRecords(invalidUpdateBlocker), nil
		}
		return readDurablePlanningRequest(ctx, db, caller, *selection.PlanningRead)
	}
	if selection.PlanningSaveRead != nil {
		if selection.RequestId != nil || selection.ExaminationId != nil || selection.Attempt != nil ||
			!validPlanningSaveRead(caller, *selection.PlanningSaveRead) {
			return blockedRecords(invalidCallerBlocker), nil
		}
		read, planning, err := readPlanningSave(ctx, db, caller, *selection.PlanningSaveRead)
		if err != nil {
			return nil, err
		}
		return &brokercontracts.ProjectRecordsResult{
			ConfiguredRules: []brokercontracts.ConfiguredPlanningRule{},
			Planning:        planning, PlanningSaveRead: read,
		}, nil
	}

	result := &brokercontracts.ProjectRecordsResult{ConfiguredRules: []brokercontracts.ConfiguredPlanningRule{}}

	var err error
	if result.Design, err = readRecord[brokercontracts.UC01ReviewLedger](ctx, db, caller.ProjectId, "", "", designRecord, "current"); err != nil {
		return nil, err
	}
	if rules, err := readRecord[brokercontracts.ConfigurePlanningRules](ctx, db, caller.ProjectId, "", "", planningRules, "current"); err != nil {
		return nil, err
	} else if rules != nil {
		result.ConfiguredRules = rules.Rules
	}
	if selection.RequestId != nil {
		if *selection.RequestId == "" {
			return blockedRecords(invalidUpdateBlocker), nil
		}
		if result.Planning, err = readRecord[brokercontracts.RequestEvidence](ctx, db, caller.ProjectId, caller.PrincipalId, string(caller.Role), planningRecord, *selection.RequestId); err != nil {
			return nil, err
		}
		if selection.PlanningSaveRead == nil && result.Planning != nil {
			result.PlanningSaveRead, err = planningSaveDiscoveryHint(ctx, db, caller, *selection.RequestId)
			if err != nil {
				return nil, err
			}
		}
	}
	if selection.ExaminationId != nil {
		if strings.TrimSpace(*selection.ExaminationId) == "" {
			return blockedRecords(invalidUpdateBlocker), nil
		}
		if result.Examination, err = readRecord[brokercontracts.RetainedExamination](ctx, db, caller.ProjectId, caller.PrincipalId, string(caller.Role), examinationRecord, *selection.ExaminationId); err != nil {
			return nil, err
		}
	}
	if selection.Attempt != nil {
		attempt := selection.Attempt
		if !sameCaller(attempt.Caller, caller) || attempt.AttemptId == "" || attempt.Operation == "" {
			return blockedRecords(invalidCallerBlocker), nil
		}
		var payload []byte
		err := db.QueryRowContext(ctx, `SELECT payload FROM project_records
			WHERE project_id = ? AND principal_id = ? AND role = ? AND record_type = ? AND record_key = ?`,
			caller.ProjectId, caller.PrincipalId, string(caller.Role), attemptPolicyRecord, attempt.AttemptId).Scan(&payload)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if err == nil {
			policy, err := decode[brokercontracts.StoredAttemptPolicy](payload)
			if err == nil && policy.ProjectId == caller.ProjectId && policy.AttemptId == attempt.AttemptId &&
				policy.Operation == attempt.Operation && policy.PolicyRevision != "" && policy.Workflow != "" &&
				policy.Step != "" && policy.RequiredTool != "" && policy.RequiredStep != "" {
				result.Policy = &policy
				return result, nil
			}
		}
		message := attemptPolicyBlocker
		result.Blocker = &message
	}
	return result, nil
}

func commitUpdate(ctx context.Context, db *sql.DB, update *brokercontracts.ProjectRecordUpdate) (*brokercontracts.StoreReceipt, error) {
	if invalidFirstUpdate(update) {
		return blockedReceipt(invalidCallerBlocker), nil
	}
	if hasUnsupportedUpdateMode(update) {
		return blockedReceipt(invalidUpdateBlocker), nil
	}
	if update.PlanningCheckpoint != nil {
		if update.Design != nil || update.Planning != nil || update.PlanningSave != nil || update.PlanningApplication != nil || update.PlanningPublication != nil || update.PlanningRules != nil || update.Examination != nil {
			return blockedReceipt(invalidUpdateBlocker), nil
		}
		return commitPlanningCheckpoint(ctx, db, update.Caller, update.PlanningCheckpoint)
	}
	if update.PlanningSave != nil {
		if update.Design != nil || update.PlanningApplication != nil || update.PlanningPublication != nil || update.PlanningRules != nil || update.Examination != nil {
			return blockedReceipt(invalidUpdateBlocker), nil
		}
		if update.Planning == nil {
			return retirePlanningSave(ctx, db, update.Caller, update.PlanningSave)
		}
		return commitPlanningSave(ctx, db, update.Caller, update.Planning, update.PlanningSave)
	}
	if update.PlanningApplication != nil {
		if update.Design != nil || update.PlanningSave != nil || update.PlanningCheckpoint != nil || update.PlanningPublication != nil || update.PlanningRules != nil || update.Examination != nil {
			return blockedReceipt(invalidUpdateBlocker), nil
		}
		return commitPlanningApplication(ctx, db, update.Caller, update.Planning, update.PlanningApplication)
	}
	if update.PlanningPublication != nil {
		if update.Design != nil || update.Planning != nil || update.PlanningSave != nil || update.PlanningCheckpoint != nil || update.PlanningApplication != nil || update.PlanningRules != nil || update.Examination != nil {
			return blockedReceipt(invalidUpdateBlocker), nil
		}
		return commitPlanningPublication(ctx, db, update.Caller, update.PlanningPublication)
	}
	count := 0
	for _, present := range []bool{update.Design != nil, update.Planning != nil, update.PlanningRules != nil, update.Examination != nil} {
		if present {
			count++
		}
	}
	if count != 1 {
		return blockedReceipt(invalidUpdateBlocker), nil
	}
	caller := update.Caller
	var err error
	switch {
	case update.Planning != nil:
		request := update.Planning
		if request.RequestId == "" || request.CallerId != caller.PrincipalId {
			return blockedReceipt(invalidCallerBlocker), nil
		}
		err = commitPlanning(ctx, db, caller, request)
	case update.PlanningRules != nil:
		if caller.Role != sysengcontracts.CallerRoleEngineer {
			return blockedReceipt(invalidCallerBlocker), nil
		}
		err = saveRecord(ctx, db, caller.ProjectId, "", "", planningRules, "current", update.PlanningRules)
	case update.Design != nil:
		if caller.Role != sysengcontracts.CallerRoleEngineer {
			return blockedReceipt(invalidCallerBlocker), nil
		}
		err = saveOrdinaryDesign(ctx, db, caller.ProjectId, update.Design)
	case update.Examination != nil:
		record := update.Examination
		if strings.TrimSpace(record.ExaminationId) == "" || !sameCaller(record.Caller, caller) {
			return blockedReceipt(invalidCallerBlocker), nil
		}
		err = saveRetainedExamination(ctx, db, caller, record)
	}
	if err != nil {
		return nil, err
	}
	return &brokercontracts.StoreReceipt{Committed: true}, nil
}

func hasUnsupportedUpdateMode(update *brokercontracts.ProjectRecordUpdate) bool {
	return update.DraftValidationRegistration != nil || update.DraftWrite != nil ||
		update.DraftRuleAuthority != nil || update.WorkingDraftSourceCommit != nil || update.ScenarioUpdates != nil
}

func commitPlanning(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, request *brokercontracts.RequestEvidence) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	activeFence, err := recordExists(ctx, tx, caller, planningSaveFenceRecord, request.RequestId)
	if err != nil {
		return err
	}
	if activeFence {
		return errors.New("planning request has an active save fence")
	}

	var owner, role string
	var payload []byte
	err = tx.QueryRowContext(ctx, `SELECT principal_id, role, payload FROM project_records
		WHERE project_id = ? AND record_type = ? AND record_key = ?`, caller.ProjectId, planningRecord, request.RequestId).Scan(&owner, &role, &payload)
	if err == nil {
		if owner != caller.PrincipalId || role != string(caller.Role) {
			return errors.New("planning request belongs to another caller")
		}
		previous, err := decode[brokercontracts.RequestEvidence](payload)
		if err != nil {
			return err
		}
		if previous.Closed {
			return errors.New("planning request is already closed")
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	payload, err = encode(request)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id, principal_id, role, record_type, record_key, payload)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (project_id, principal_id, role, record_type, record_key)
		DO UPDATE SET payload = excluded.payload`, caller.ProjectId, caller.PrincipalId, string(caller.Role), planningRecord, request.RequestId, payload); err != nil {
		return err
	}
	return tx.Commit()
}

func saveRecord(ctx context.Context, db *sql.DB, projectID, principalID, role, kind, key string, value any) error {
	payload, err := encode(value)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id, principal_id, role, record_type, record_key, payload)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (project_id, principal_id, role, record_type, record_key)
		DO UPDATE SET payload = excluded.payload`, projectID, principalID, role, kind, key, payload); err != nil {
		return err
	}
	return tx.Commit()
}

func saveRetainedExamination(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, record *brokercontracts.RetainedExamination) error {
	payload, err := encode(record)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id, principal_id, role, record_type, record_key, payload)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (project_id, principal_id, role, record_type, record_key) DO NOTHING`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), examinationRecord, record.ExaminationId, payload)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if inserted == 1 {
		return tx.Commit()
	}

	var existingPayload []byte
	if err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records
		WHERE project_id = ? AND principal_id = ? AND role = ? AND record_type = ? AND record_key = ?`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), examinationRecord, record.ExaminationId).Scan(&existingPayload); err != nil {
		return err
	}
	existing, err := decode[brokercontracts.RetainedExamination](existingPayload)
	if err != nil {
		return err
	}
	if !sameRetainedExamination(existing, *record) {
		return errors.New("examination ID already retains different evidence")
	}
	return nil
}

func sameRetainedExamination(left, right brokercontracts.RetainedExamination) bool {
	return left.ExaminationId == right.ExaminationId && sameCaller(left.Caller, right.Caller) &&
		left.Examined.SnapshotId == right.Examined.SnapshotId && left.Examined.Scope == right.Examined.Scope &&
		left.Examined.Accessible == right.Examined.Accessible && left.Examined.ClearScope == right.Examined.ClearScope &&
		slices.Equal(left.Examined.CitedEvidence, right.Examined.CitedEvidence) &&
		slices.Equal(left.Examined.Gaps, right.Examined.Gaps)
}

func readRecord[T any](ctx context.Context, query rowQuerier, projectID, principalID, role, kind, key string) (*T, error) {
	var payload []byte
	err := query.QueryRowContext(ctx, `SELECT payload FROM project_records
		WHERE project_id = ? AND principal_id = ? AND role = ? AND record_type = ? AND record_key = ?`, projectID, principalID, role, kind, key).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	value, err := decode[T](payload)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func encode(value any) ([]byte, error) {
	var payload bytes.Buffer
	if err := gob.NewEncoder(&payload).Encode(value); err != nil {
		return nil, err
	}
	return payload.Bytes(), nil
}

func decode[T any](payload []byte) (T, error) {
	var value T
	err := gob.NewDecoder(bytes.NewReader(payload)).Decode(&value)
	return value, err
}

func validCaller(caller sysengcontracts.AuthenticatedCaller) bool {
	return strings.TrimSpace(caller.PrincipalId) != "" && strings.TrimSpace(caller.ProjectId) != "" &&
		(caller.Role == sysengcontracts.CallerRoleAgent || caller.Role == sysengcontracts.CallerRoleEngineer)
}

func sameCaller(left, right sysengcontracts.AuthenticatedCaller) bool {
	return left.PrincipalId == right.PrincipalId && left.ProjectId == right.ProjectId && left.Role == right.Role
}

func blockedRecords(message string) *brokercontracts.ProjectRecordsResult {
	return &brokercontracts.ProjectRecordsResult{ConfiguredRules: []brokercontracts.ConfiguredPlanningRule{}, Blocker: &message}
}

func blockedReceipt(message string) *brokercontracts.StoreReceipt {
	return &brokercontracts.StoreReceipt{Blocker: &message}
}

func send[T any](ctx context.Context, channel chan<- T, value T) error {
	select {
	case channel <- value:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
