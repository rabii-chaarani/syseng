package projectRecords

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"reflect"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const (
	planningSaveFenceRecord       = "planning-save-fence"
	planningSaveCheckpointRecord  = "planning-save-checkpoint"
	planningSaveReceiptRecord     = "planning-save-receipt"
	planningSaveApplicationRecord = "planning-save-application"
	planningSavePublicationRecord = "planning-save-publication"
)

type planningSaveFence struct {
	Original brokercontracts.PlanningSaveExchange
}

func init() {
	gob.Register(sysengcontracts.ContinuePlanning{})
}

func validPlanningSaveExchange(caller sysengcontracts.AuthenticatedCaller, exchange brokercontracts.PlanningSaveExchange) bool {
	if !validCaller(caller) || !sameCaller(caller, exchange.Caller) || exchange.EffectId == "" ||
		exchange.EffectId != exchange.Exchange.InvocationId || exchange.Exchange.RequestId != "save" ||
		exchange.PlanningRequestId == "" || len(exchange.PayloadId) != 64 {
		return false
	}
	if _, err := hex.DecodeString(exchange.PayloadId); err != nil {
		return false
	}
	return exchange.PinnedRevisionKey == nil || *exchange.PinnedRevisionKey != ""
}

func validPlanningSaveRead(caller sysengcontracts.AuthenticatedCaller, query brokercontracts.PlanningSaveRead) bool {
	return validPlanningSaveExchange(caller, query.Original) &&
		query.Exchange.InvocationId != "" && query.Exchange.RequestId != "" && query.Exchange != query.Original.Exchange
}

func validatePlanningCheckpoint(caller sysengcontracts.AuthenticatedCaller, checkpoint brokercontracts.PlanningSaveCheckpoint) bool {
	if !validPlanningSaveExchange(caller, checkpoint.Original) || checkpoint.OwnerContextBase64 == "" ||
		(checkpoint.PreviousCheckpointIdentity != nil && *checkpoint.PreviousCheckpointIdentity == "") ||
		len(checkpoint.Queued) != len(checkpoint.QueuedDispatches) {
		return false
	}
	identity, err := brokercontracts.PlanningCheckpointIdentity(checkpoint)
	if err != nil || identity == "" || identity != checkpoint.CheckpointIdentity {
		return false
	}
	ownerContext, err := brokercontracts.DecodePlanningOwnerContext(checkpoint.OwnerContextBase64)
	if err != nil {
		return false
	}
	ownerQueue, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](ownerContext.Fields["queued"], nil)
	if err != nil || !slices.Equal(ownerQueue, checkpoint.Queued) {
		return false
	}
	seen := make(map[string]struct{}, len(checkpoint.Queued))
	for i, queued := range checkpoint.Queued {
		dispatch := checkpoint.QueuedDispatches[i]
		if queued.InvocationId == "" || queued.InvocationId == checkpoint.Original.Exchange.InvocationId ||
			queued.RequestIdentity != checkpoint.Original.PlanningRequestId ||
			queued.AuthenticatedCaller != checkpoint.Original.Caller.PrincipalId || !queued.BoundToOwner ||
			dispatch.InvocationId != queued.InvocationId || !validCaller(dispatch.Caller) ||
			!sameCaller(dispatch.Caller, checkpoint.Original.Caller) {
			return false
		}
		if _, exists := seen[queued.InvocationId]; exists {
			return false
		}
		seen[queued.InvocationId] = struct{}{}
		switch request := dispatch.Request.(type) {
		case sysengcontracts.ContinuePlanning:
			if request.RequestId != checkpoint.Original.PlanningRequestId {
				return false
			}
		case *sysengcontracts.ContinuePlanning:
			if request == nil || request.RequestId != checkpoint.Original.PlanningRequestId {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func commitPlanningCheckpoint(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, checkpoint *brokercontracts.PlanningSaveCheckpoint) (*brokercontracts.StoreReceipt, error) {
	if checkpoint == nil || !validatePlanningCheckpoint(caller, *checkpoint) {
		return blockedReceipt(invalidCallerBlocker), nil
	}
	tx, err := beginPlanningWrite(ctx, db, caller)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	current, currentBytes, err := loadPlanningSaveFence(ctx, tx, caller, checkpoint.Original.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	if current == nil {
		open, err := hasOpenPlanningRecord(ctx, tx, caller, checkpoint.Original)
		if err != nil {
			return nil, err
		}
		if checkpoint.PreviousCheckpointIdentity != nil || !open {
			return blockedReceipt(storeWriteBlocker), nil
		}
		if err := insertRecordTx(ctx, tx, caller, planningSaveCheckpointRecord, checkpoint.Original.EffectId, checkpoint); err != nil {
			return nil, err
		}
		if err := insertRecordTx(ctx, tx, caller, planningSaveFenceRecord, checkpoint.Original.PlanningRequestId,
			&planningSaveFence{Original: checkpoint.Original}); err != nil {
			return nil, err
		}
	} else if brokercontracts.SamePlanningSaveExchange(current.Original, checkpoint.Original) {
		previous, previousBytes, err := loadPlanningSaveCheckpoint(ctx, tx, caller, checkpoint.Original.EffectId)
		if err != nil {
			return nil, err
		}
		receipt, _, err := loadPlanningSaveReceipt(ctx, tx, caller, checkpoint.Original.EffectId)
		if err != nil {
			return nil, err
		}
		applicationExists, err := recordExists(ctx, tx, caller, planningSaveApplicationRecord, checkpoint.Original.EffectId)
		if err != nil {
			return nil, err
		}
		record, _, err := loadPlanningRecord(ctx, tx, caller, checkpoint.Original.PlanningRequestId)
		if err != nil {
			return nil, err
		}
		if previous == nil || !validStoredCheckpoint(*previous, current.Original) || checkpoint.PreviousCheckpointIdentity == nil ||
			*checkpoint.PreviousCheckpointIdentity != previous.CheckpointIdentity ||
			!samePlanningContextOutsideQueue(*previous, *checkpoint) ||
			!planningQueueAppend(previous, checkpoint) ||
			!planningRecordAllowsQueueAppend(caller, record, checkpoint.Original, receipt) || applicationExists {
			return blockedReceipt(storeWriteBlocker), nil
		}
		if err := replaceRecordTx(ctx, tx, caller, planningSaveCheckpointRecord, checkpoint.Original.EffectId, previousBytes, checkpoint); err != nil {
			return nil, err
		}
	} else {
		if checkpoint.PreviousCheckpointIdentity != nil ||
			!samePlanningRetry(current.Original, checkpoint.Original) {
			return blockedReceipt(storeWriteBlocker), nil
		}
		previous, _, err := loadPlanningSaveCheckpoint(ctx, tx, caller, current.Original.EffectId)
		if err != nil {
			return nil, err
		}
		receipt, _, err := loadPlanningSaveReceipt(ctx, tx, caller, current.Original.EffectId)
		if err != nil {
			return nil, err
		}
		application, _, err := loadPlanningSaveApplication(ctx, tx, caller, current.Original.EffectId)
		if err != nil {
			return nil, err
		}
		open, err := hasOpenPlanningRecord(ctx, tx, caller, checkpoint.Original)
		if err != nil {
			return nil, err
		}
		if previous == nil || receipt == nil || application == nil ||
			!appliedNonCommit(ctx, tx, caller, current.Original, previous, receipt, application) ||
			!samePlanningRetry(current.Original, checkpoint.Original) ||
			!planningRetryReadmissionMatches(previous, *application, *checkpoint) ||
			!open {
			return blockedReceipt(storeWriteBlocker), nil
		}
		if err := insertRecordTx(ctx, tx, caller, planningSaveCheckpointRecord, checkpoint.Original.EffectId, checkpoint); err != nil {
			return nil, err
		}
		if err := replaceRecordTx(ctx, tx, caller, planningSaveFenceRecord, checkpoint.Original.PlanningRequestId, currentBytes,
			&planningSaveFence{Original: checkpoint.Original}); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	identity := checkpoint.CheckpointIdentity
	return &brokercontracts.StoreReceipt{Committed: true, PlanningCheckpointIdentity: &identity}, nil
}

func planningQueueAppend(previous, next *brokercontracts.PlanningSaveCheckpoint) bool {
	if len(next.Queued) != len(previous.Queued)+1 || len(next.QueuedDispatches) != len(previous.QueuedDispatches)+1 {
		return false
	}
	return sameOrderedPrefix(previous.Queued, next.Queued) &&
		sameOrderedPrefix(previous.QueuedDispatches, next.QueuedDispatches)
}

func sameOrderedPrefix[T any](previous, next []T) bool {
	return len(previous) <= len(next) && (len(previous) == 0 || reflect.DeepEqual(previous, next[:len(previous)]))
}

func samePlanningContextOutsideQueue(previous, next brokercontracts.PlanningSaveCheckpoint) bool {
	prior, err := brokercontracts.DecodePlanningOwnerContext(previous.OwnerContextBase64)
	if err != nil {
		return false
	}
	later, err := brokercontracts.DecodePlanningOwnerContext(next.OwnerContextBase64)
	if err != nil {
		return false
	}
	priorQueue, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](prior.Fields["queued"], nil)
	if err != nil || !slices.Equal(priorQueue, previous.Queued) {
		return false
	}
	laterQueue, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](later.Fields["queued"], nil)
	if err != nil || !slices.Equal(laterQueue, next.Queued) {
		return false
	}
	delete(prior.Fields, "queued")
	delete(later.Fields, "queued")
	return reflect.DeepEqual(prior, later)
}

func planningRecordAllowsQueueAppend(caller sysengcontracts.AuthenticatedCaller, record *brokercontracts.RequestEvidence, original brokercontracts.PlanningSaveExchange, receipt *brokercontracts.StoreReceipt) bool {
	if receipt == nil {
		return openPlanningRecordMatchesCandidate(record, caller, original)
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(original, receipt)
	if err != nil {
		return false
	}
	if disposition == brokercontracts.PlanningStoreDispositionCommitted {
		return validAppliedPlanningRecord(caller, record, original, disposition)
	}
	return disposition == brokercontracts.PlanningStoreDispositionNotCommitted &&
		openPlanningRecordMatchesCandidate(record, caller, original)
}

func samePlanningRetry(previous, next brokercontracts.PlanningSaveExchange) bool {
	return previous.Caller == next.Caller && previous.PlanningRequestId == next.PlanningRequestId &&
		previous.PayloadId == next.PayloadId && samePlanningRevisionPin(previous.PinnedRevisionKey, next.PinnedRevisionKey) &&
		previous.EffectId != next.EffectId && previous.Exchange.InvocationId != next.Exchange.InvocationId
}

func planningRetryReadmissionMatches(previous *brokercontracts.PlanningSaveCheckpoint, application brokercontracts.PlanningSaveApplicationReceipt, next brokercontracts.PlanningSaveCheckpoint) bool {
	if previous == nil || len(application.PendingRetries) != len(previous.Queued) ||
		!slices.Equal(application.PendingRetries, previous.Queued) {
		return false
	}
	if len(application.PendingRetries) == 0 {
		return len(next.Queued) == 0 && len(next.QueuedDispatches) == 0
	}
	head := application.PendingRetries[0]
	if next.Original.EffectId != head.InvocationId || next.Original.Exchange.InvocationId != head.InvocationId ||
		len(previous.QueuedDispatches) != len(previous.Queued) ||
		len(next.Queued) != len(previous.Queued)-1 || len(next.QueuedDispatches) != len(previous.QueuedDispatches)-1 {
		return false
	}
	return slices.Equal(next.Queued, previous.Queued[1:]) &&
		sameOrderedPrefix(next.QueuedDispatches, previous.QueuedDispatches[1:])
}

func samePlanningRevisionPin(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func hasOpenPlanningRecord(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, original brokercontracts.PlanningSaveExchange) (bool, error) {
	record, _, err := loadPlanningRecord(ctx, query, caller, original.PlanningRequestId)
	return openPlanningRecordMatchesCandidate(record, caller, original), err
}

func validOpenPlanningRecord(record *brokercontracts.RequestEvidence, caller sysengcontracts.AuthenticatedCaller, original brokercontracts.PlanningSaveExchange) bool {
	return record != nil && !record.Closed && record.RequestId == original.PlanningRequestId &&
		record.CallerId == caller.PrincipalId && record.ModelRevision != "" && len(record.ScenarioSelections) != 0 &&
		len(record.UnresolvedSelections) == 0
}

func openPlanningRecordMatchesCandidate(record *brokercontracts.RequestEvidence, caller sysengcontracts.AuthenticatedCaller, original brokercontracts.PlanningSaveExchange) bool {
	if !validOpenPlanningRecord(record, caller, original) {
		return false
	}
	if record.Plan == nil {
		return true
	}
	completed := *record
	completed.Closed = true
	identity, err := brokercontracts.PlanningSavePayloadIdentity(caller, original.PinnedRevisionKey, completed)
	return err == nil && identity == original.PayloadId
}

func retirePlanningSave(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, original *brokercontracts.PlanningSaveExchange) (*brokercontracts.StoreReceipt, error) {
	if original == nil || !validPlanningSaveExchange(caller, *original) {
		return blockedReceipt(invalidCallerBlocker), nil
	}
	tx, err := beginPlanningWrite(ctx, db, caller)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	fence, _, err := loadPlanningSaveFence(ctx, tx, caller, original.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	checkpoint, _, err := loadPlanningSaveCheckpoint(ctx, tx, caller, original.EffectId)
	if err != nil {
		return nil, err
	}
	previousReceipt, _, err := loadPlanningSaveReceipt(ctx, tx, caller, original.EffectId)
	if err != nil {
		return nil, err
	}
	applicationExists, err := recordExists(ctx, tx, caller, planningSaveApplicationRecord, original.EffectId)
	if err != nil {
		return nil, err
	}
	record, _, err := loadPlanningRecord(ctx, tx, caller, original.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	if fence == nil || !brokercontracts.SamePlanningSaveExchange(fence.Original, *original) ||
		checkpoint == nil || !validStoredCheckpoint(*checkpoint, *original) || previousReceipt != nil || applicationExists ||
		!openPlanningRecordMatchesCandidate(record, caller, *original) {
		return blockedReceipt(storeWriteBlocker), nil
	}
	receipt, err := persistNotCommittedTx(ctx, tx, caller, *original, storeWriteBlocker)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return receipt, nil
}

func commitPlanningSave(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, request *brokercontracts.RequestEvidence, exchange *brokercontracts.PlanningSaveExchange) (*brokercontracts.StoreReceipt, error) {
	if exchange == nil || request == nil || !validPlanningSaveExchange(caller, *exchange) {
		return blockedReceipt(invalidCallerBlocker), nil
	}
	tx, err := beginPlanningWrite(ctx, db, caller)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	fence, _, err := loadPlanningSaveFence(ctx, tx, caller, exchange.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	checkpoint, _, err := loadPlanningSaveCheckpoint(ctx, tx, caller, exchange.EffectId)
	if err != nil {
		return nil, err
	}
	receiptExists, err := recordExists(ctx, tx, caller, planningSaveReceiptRecord, exchange.EffectId)
	if err != nil {
		return nil, err
	}
	applicationExists, err := recordExists(ctx, tx, caller, planningSaveApplicationRecord, exchange.EffectId)
	if err != nil {
		return nil, err
	}
	if fence == nil || !brokercontracts.SamePlanningSaveExchange(fence.Original, *exchange) ||
		checkpoint == nil || !brokercontracts.SamePlanningSaveExchange(checkpoint.Original, *exchange) ||
		!validStoredCheckpoint(*checkpoint, *exchange) || receiptExists || applicationExists {
		return blockedReceipt(storeWriteBlocker), nil
	}
	previous, previousBytes, err := loadPlanningRecord(ctx, tx, caller, exchange.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	if !validSaveCandidate(caller, previous, request, *exchange) {
		receipt, err := persistNotCommittedTx(ctx, tx, caller, *exchange, storeWriteBlocker)
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return receipt, nil
	}
	if _, err := tx.ExecContext(ctx, "SAVEPOINT planning_save"); err != nil {
		return nil, err
	}
	if err := replaceRecordTx(ctx, tx, caller, planningRecord, exchange.PlanningRequestId, previousBytes, request); err != nil {
		if rollbackErr := rollbackPlanningSavepoint(tx); rollbackErr != nil {
			return nil, errors.Join(err, rollbackErr)
		}
		receipt, persistErr := persistNotCommittedTx(ctx, tx, caller, *exchange, err.Error())
		if persistErr != nil {
			return nil, errors.Join(err, persistErr)
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return nil, commitErr
		}
		return receipt, nil
	}

	receiptID, err := newPlanningSaveReceiptID()
	if err != nil {
		return nil, err
	}
	result := &brokercontracts.StoreReceipt{
		Committed: true,
		PlanningResult: &brokercontracts.PlanningStoreResult{
			Saved: *exchange, ReceiptId: receiptID, Disposition: brokercontracts.PlanningStoreDispositionCommitted,
		},
	}
	if err := insertRecordTx(ctx, tx, caller, planningSaveReceiptRecord, exchange.EffectId, result); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "RELEASE planning_save"); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}

func validStoredCheckpoint(checkpoint brokercontracts.PlanningSaveCheckpoint, exchange brokercontracts.PlanningSaveExchange) bool {
	return brokercontracts.SamePlanningSaveExchange(checkpoint.Original, exchange) &&
		validatePlanningCheckpoint(exchange.Caller, checkpoint)
}

func validSaveCandidate(caller sysengcontracts.AuthenticatedCaller, previous, request *brokercontracts.RequestEvidence, exchange brokercontracts.PlanningSaveExchange) bool {
	if !openPlanningRecordMatchesCandidate(previous, caller, exchange) || request == nil || !request.Closed ||
		request.RequestId != exchange.PlanningRequestId || request.CallerId != caller.PrincipalId ||
		request.ModelRevision != previous.ModelRevision || len(request.UnresolvedSelections) != 0 ||
		request.Plan == nil || len(request.Plan.Tasks) == 0 || len(request.ScenarioSelections) == 0 ||
		!reflect.DeepEqual(request.ScenarioSelections, previous.ScenarioSelections) {
		return false
	}
	identity, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, *request)
	return err == nil && identity == exchange.PayloadId
}

func persistNotCommittedTx(ctx context.Context, tx *sql.Tx, caller sysengcontracts.AuthenticatedCaller, exchange brokercontracts.PlanningSaveExchange, message string) (*brokercontracts.StoreReceipt, error) {
	receiptID, err := newPlanningSaveReceiptID()
	if err != nil {
		return nil, err
	}
	diagnostic := base64.StdEncoding.EncodeToString([]byte(message))
	receipt := &brokercontracts.StoreReceipt{
		Blocker: &message,
		PlanningResult: &brokercontracts.PlanningStoreResult{
			Saved: exchange, ReceiptId: receiptID, Disposition: brokercontracts.PlanningStoreDispositionNotCommitted,
			DiagnosticBytesBase64: &diagnostic,
		},
	}
	if _, err := brokercontracts.VerifiedPlanningStoreOutcome(exchange, receipt); err != nil {
		return nil, err
	}
	return receipt, insertRecordTx(ctx, tx, caller, planningSaveReceiptRecord, exchange.EffectId, receipt)
}

func commitPlanningPublication(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, publication *brokercontracts.PlanningReplyPublicationEvidence) (*brokercontracts.StoreReceipt, error) {
	if publication == nil || !validPlanningSaveExchange(caller, publication.Saved) {
		return blockedReceipt(invalidCallerBlocker), nil
	}
	tx, err := beginPlanningWrite(ctx, db, caller)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	fence, _, err := loadPlanningSaveFence(ctx, tx, caller, publication.Saved.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	checkpoint, _, err := loadPlanningSaveCheckpoint(ctx, tx, caller, publication.Saved.EffectId)
	if err != nil {
		return nil, err
	}
	receipt, _, err := loadPlanningSaveReceipt(ctx, tx, caller, publication.Saved.EffectId)
	if err != nil {
		return nil, err
	}
	applicationExists, err := recordExists(ctx, tx, caller, planningSaveApplicationRecord, publication.Saved.EffectId)
	if err != nil {
		return nil, err
	}
	record, _, err := loadPlanningRecord(ctx, tx, caller, publication.Saved.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	if fence == nil || !brokercontracts.SamePlanningSaveExchange(fence.Original, publication.Saved) ||
		checkpoint == nil || !validStoredCheckpoint(*checkpoint, publication.Saved) ||
		!validStoredReceipt(publication.Saved, receipt) ||
		!validAppliedPlanningRecord(caller, record, publication.Saved, brokercontracts.PlanningStoreDispositionCommitted) {
		return blockedReceipt(storeWriteBlocker), nil
	}
	identity, err := brokercontracts.VerifiedPlanningPublication(publication.Saved, receipt, record, publication)
	if err != nil || identity == "" {
		return blockedReceipt(storeWriteBlocker), nil
	}
	previous, _, err := loadPlanningSavePublication(ctx, tx, caller, publication.Saved.EffectId)
	if err != nil {
		return nil, err
	}
	if previous != nil {
		previousIdentity, err := brokercontracts.VerifiedPlanningPublication(publication.Saved, receipt, record, previous)
		if err != nil || previousIdentity != identity {
			return blockedReceipt(storeWriteBlocker), nil
		}
	} else if applicationExists {
		return blockedReceipt(storeWriteBlocker), nil
	} else if err := insertRecordTx(ctx, tx, caller, planningSavePublicationRecord, publication.Saved.EffectId, publication); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &brokercontracts.StoreReceipt{Committed: true, PlanningPublicationIdentity: &identity}, nil
}

func verifiedPlanningPublicationIdentity(original brokercontracts.PlanningSaveExchange, receipt *brokercontracts.StoreReceipt, record *brokercontracts.RequestEvidence, publication *brokercontracts.PlanningReplyPublicationEvidence) (string, bool) {
	if publication == nil || !validStoredReceipt(original, receipt) || record == nil {
		return "", false
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(original, receipt)
	if err != nil || disposition != brokercontracts.PlanningStoreDispositionCommitted ||
		!validAppliedPlanningRecord(original.Caller, record, original, disposition) {
		return "", false
	}
	identity, err := brokercontracts.VerifiedPlanningPublication(original, receipt, record, publication)
	return identity, err == nil && identity != ""
}

func newPlanningSaveReceiptID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}

func rollbackPlanningSavepoint(tx *sql.Tx) error {
	if _, err := tx.Exec("ROLLBACK TO planning_save"); err != nil {
		return err
	}
	_, err := tx.Exec("RELEASE planning_save")
	return err
}

func commitPlanningApplication(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, update *brokercontracts.RequestEvidence, application *brokercontracts.PlanningSaveApplicationReceipt) (*brokercontracts.StoreReceipt, error) {
	if application == nil || !validPlanningSaveExchange(caller, application.Original) {
		return blockedReceipt(invalidCallerBlocker), nil
	}
	tx, err := beginPlanningWrite(ctx, db, caller)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	fence, _, err := loadPlanningSaveFence(ctx, tx, caller, application.Original.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	checkpoint, _, err := loadPlanningSaveCheckpoint(ctx, tx, caller, application.Original.EffectId)
	if err != nil {
		return nil, err
	}
	receipt, _, err := loadPlanningSaveReceipt(ctx, tx, caller, application.Original.EffectId)
	if err != nil {
		return nil, err
	}
	publication, _, err := loadPlanningSavePublication(ctx, tx, caller, application.Original.EffectId)
	if err != nil {
		return nil, err
	}
	applicationExists, err := recordExists(ctx, tx, caller, planningSaveApplicationRecord, application.Original.EffectId)
	if err != nil {
		return nil, err
	}
	if fence == nil || !brokercontracts.SamePlanningSaveExchange(fence.Original, application.Original) ||
		checkpoint == nil || !validStoredCheckpoint(*checkpoint, application.Original) ||
		!validStoredReceipt(application.Original, receipt) || applicationExists {
		return blockedReceipt(storeWriteBlocker), nil
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(application.Original, receipt)
	if err != nil {
		return blockedReceipt(storeWriteBlocker), nil
	}
	current, currentBytes, err := loadPlanningRecord(ctx, tx, caller, application.Original.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	accepted := current
	if update != nil {
		if disposition == brokercontracts.PlanningStoreDispositionCommitted {
			if current == nil || !reflect.DeepEqual(current, update) {
				return blockedReceipt(storeWriteBlocker), nil
			}
		} else if !sameOpenPlanningInputs(current, update, caller, application.Original) {
			return blockedReceipt(storeWriteBlocker), nil
		}
		accepted = update
	}
	if !validPlanningSettlementApplication(application, *checkpoint, receipt, accepted, disposition, publication) {
		return blockedReceipt(storeWriteBlocker), nil
	}
	if update != nil && disposition == brokercontracts.PlanningStoreDispositionNotCommitted &&
		!reflect.DeepEqual(current, update) {
		if currentBytes == nil {
			return blockedReceipt(storeWriteBlocker), nil
		}
		if err := replaceRecordTx(ctx, tx, caller, planningRecord, application.Original.PlanningRequestId, currentBytes, update); err != nil {
			return nil, err
		}
	}
	if err := insertRecordTx(ctx, tx, caller, planningSaveApplicationRecord, application.Original.EffectId, application); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	identity := application.CheckpointIdentity
	return &brokercontracts.StoreReceipt{Committed: true, PlanningCheckpointIdentity: &identity}, nil
}

func sameOpenPlanningInputs(current, update *brokercontracts.RequestEvidence, caller sysengcontracts.AuthenticatedCaller, exchange brokercontracts.PlanningSaveExchange) bool {
	return validOpenPlanningRecord(current, caller, exchange) && update != nil && !update.Closed &&
		update.RequestId == current.RequestId && update.CallerId == current.CallerId &&
		update.ModelRevision == current.ModelRevision &&
		reflect.DeepEqual(update.ScenarioSelections, current.ScenarioSelections) &&
		len(update.UnresolvedSelections) == 0
}

func validAppliedPlanningRecord(caller sysengcontracts.AuthenticatedCaller, record *brokercontracts.RequestEvidence, exchange brokercontracts.PlanningSaveExchange, disposition brokercontracts.PlanningStoreDisposition) bool {
	if record == nil || record.RequestId != exchange.PlanningRequestId || record.CallerId != caller.PrincipalId ||
		record.ModelRevision == "" || len(record.UnresolvedSelections) != 0 || record.Plan == nil || len(record.Plan.Tasks) == 0 {
		return false
	}
	if disposition == brokercontracts.PlanningStoreDispositionCommitted {
		identity, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, *record)
		return record.Closed && err == nil && identity == exchange.PayloadId
	}
	if disposition != brokercontracts.PlanningStoreDispositionNotCommitted || record.Closed {
		return false
	}
	completed := *record
	completed.Closed = true
	identity, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, completed)
	return err == nil && identity == exchange.PayloadId
}

func validPlanningApplication(application brokercontracts.PlanningSaveApplicationReceipt, checkpoint brokercontracts.PlanningSaveCheckpoint, receipt *brokercontracts.StoreReceipt, record *brokercontracts.RequestEvidence, disposition brokercontracts.PlanningStoreDisposition) bool {
	if !brokercontracts.SamePlanningSaveExchange(application.Original, checkpoint.Original) ||
		application.StoreReceiptId == "" || receipt == nil || receipt.PlanningResult == nil ||
		application.StoreReceiptId != receipt.PlanningResult.ReceiptId ||
		application.CheckpointIdentity != checkpoint.CheckpointIdentity || application.AcceptedStateIdentity == "" ||
		application.QueueDispositionIdentity == "" || !brokercontracts.PlanningQueueMatchesApplication(checkpoint, application, disposition) {
		return false
	}
	queueIdentity, err := brokercontracts.PlanningQueueDispositionIdentity(application)
	if err != nil || queueIdentity != application.QueueDispositionIdentity {
		return false
	}
	if record == nil {
		return true
	}
	acceptedIdentity, err := brokercontracts.PlanningSavePayloadIdentity(application.Original.Caller, application.Original.PinnedRevisionKey, *record)
	return err == nil && acceptedIdentity == application.AcceptedStateIdentity
}

func validPlanningSettlementApplication(application *brokercontracts.PlanningSaveApplicationReceipt, checkpoint brokercontracts.PlanningSaveCheckpoint, receipt *brokercontracts.StoreReceipt, record *brokercontracts.RequestEvidence, disposition brokercontracts.PlanningStoreDisposition, publication *brokercontracts.PlanningReplyPublicationEvidence) bool {
	if application == nil || !validAppliedPlanningRecord(application.Original.Caller, record, application.Original, disposition) ||
		!validPlanningApplication(*application, checkpoint, receipt, record, disposition) {
		return false
	}
	if disposition == brokercontracts.PlanningStoreDispositionCommitted {
		_, verified := verifiedPlanningPublicationIdentity(application.Original, receipt, record, publication)
		return verified
	}
	return disposition == brokercontracts.PlanningStoreDispositionNotCommitted && publication == nil
}

func appliedNonCommit(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, original brokercontracts.PlanningSaveExchange, checkpoint *brokercontracts.PlanningSaveCheckpoint, receipt *brokercontracts.StoreReceipt, application *brokercontracts.PlanningSaveApplicationReceipt) bool {
	if application == nil || !validStoredReceipt(original, receipt) {
		return false
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(original, receipt)
	if err != nil || disposition != brokercontracts.PlanningStoreDispositionNotCommitted || checkpoint == nil ||
		!validStoredCheckpoint(*checkpoint, original) || !validPlanningApplication(*application, *checkpoint, receipt, nil, disposition) {
		return false
	}
	record, _, err := loadPlanningRecord(ctx, query, caller, original.PlanningRequestId)
	if err != nil || !validAppliedPlanningRecord(caller, record, original, disposition) {
		return false
	}
	identity, err := brokercontracts.PlanningSavePayloadIdentity(caller, original.PinnedRevisionKey, *record)
	return err == nil && identity == application.AcceptedStateIdentity
}

func validStoredReceipt(exchange brokercontracts.PlanningSaveExchange, receipt *brokercontracts.StoreReceipt) bool {
	if receipt == nil || receipt.PlanningResult == nil {
		return false
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(exchange, receipt)
	return err == nil && disposition != brokercontracts.PlanningStoreDispositionUnresolved
}

func planningSaveDiscoveryHint(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, requestID string) (*brokercontracts.PlanningSaveReadReceipt, error) {
	fence, _, err := loadPlanningSaveFence(ctx, db, caller, requestID)
	if err != nil || fence == nil || !sameCaller(caller, fence.Original.Caller) {
		return nil, err
	}
	checkpoint, _, err := loadPlanningSaveCheckpoint(ctx, db, caller, fence.Original.EffectId)
	if err != nil || checkpoint == nil || !validStoredCheckpoint(*checkpoint, fence.Original) {
		return nil, err
	}
	return &brokercontracts.PlanningSaveReadReceipt{
		Query: brokercontracts.PlanningSaveRead{Original: fence.Original}, CurrentCheckpoint: checkpoint,
	}, nil
}

func validPlanningInputRead(caller sysengcontracts.AuthenticatedCaller, read brokercontracts.PlanningInputReadKey) bool {
	return sameCaller(caller, read.Caller) && read.Kind == brokercontracts.PlanningInputReadKindDurableAcceptedRequest &&
		read.PlanningRequestId != "" && read.Exchange.InvocationId != "" && read.Exchange.RequestId != "" &&
		read.RevisionKey == nil && read.PinnedRevisionKey == nil && read.ConfigurationIdentity == nil
}

func readDurablePlanningRequest(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, key brokercontracts.PlanningInputReadKey) (*brokercontracts.ProjectRecordsResult, error) {
	if key.Kind == brokercontracts.PlanningInputReadKindConfiguredRules && brokercontracts.PlanningAdmissionEnabled() {
		return readPlanningConfiguration(ctx, db, caller, key)
	}
	if !validPlanningInputRead(caller, key) {
		return blockedRecords(invalidCallerBlocker), nil
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result := &brokercontracts.ProjectRecordsResult{ConfiguredRules: []brokercontracts.ConfiguredPlanningRule{}}
	receipt := &brokercontracts.PlanningInputReadReceipt{Read: key, Status: brokercontracts.PlanningInputReadStatusUnestablished}
	result.PlanningRead = receipt
	record, _, err := loadPlanningRecord(ctx, tx, caller, key.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	if record == nil {
		receipt.Status = brokercontracts.PlanningInputReadStatusVerifiedAbsent
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return result, nil
	}
	result.Planning = record
	receipt.Status = brokercontracts.PlanningInputReadStatusObserved

	fence, _, err := loadPlanningSaveFence(ctx, tx, caller, key.PlanningRequestId)
	if err != nil {
		return nil, err
	}
	var checkpoint *brokercontracts.PlanningSaveCheckpoint
	var storeReceipt *brokercontracts.StoreReceipt
	var application *brokercontracts.PlanningSaveApplicationReceipt
	var publication *brokercontracts.PlanningReplyPublicationEvidence
	if fence != nil && sameCaller(caller, fence.Original.Caller) &&
		validPlanningSaveExchange(caller, fence.Original) {
		checkpoint, _, err = loadPlanningSaveCheckpoint(ctx, tx, caller, fence.Original.EffectId)
		if err != nil {
			return nil, err
		}
		if checkpoint != nil && validStoredCheckpoint(*checkpoint, fence.Original) {
			result.PlanningSaveRead = &brokercontracts.PlanningSaveReadReceipt{
				Query: brokercontracts.PlanningSaveRead{Original: fence.Original}, CurrentCheckpoint: checkpoint,
			}
			storeReceipt, _, err = loadPlanningSaveReceipt(ctx, tx, caller, fence.Original.EffectId)
			if err != nil {
				return nil, err
			}
			if validStoredReceipt(fence.Original, storeReceipt) {
				result.PlanningSaveRead.OriginalReceipt = storeReceipt
				publication, _, err = loadPlanningSavePublication(ctx, tx, caller, fence.Original.EffectId)
				if err != nil {
					return nil, err
				}
				application, _, err = loadPlanningSaveApplication(ctx, tx, caller, fence.Original.EffectId)
				if err != nil {
					return nil, err
				}
			}
		}
	}

	pin, err := readAcceptedPin(ctx, tx, caller, record)
	if err != nil {
		return nil, err
	}
	receipt.EstablishedPin = copyPlanningPin(pin)
	if pin != nil && fence != nil && (fence.Original.PinnedRevisionKey == nil || *pin != *fence.Original.PinnedRevisionKey) {
		return nil, errors.New("checkpoint changed planning pin")
	}
	verifiedNonCommit := false
	if checkpoint != nil && fence != nil && storeReceipt != nil && application != nil {
		disposition, outcomeErr := brokercontracts.VerifiedPlanningStoreOutcome(fence.Original, storeReceipt)
		if outcomeErr == nil && validPlanningSettlementApplication(application, *checkpoint, storeReceipt, record, disposition, publication) {
			pin = copyPlanningPin(fence.Original.PinnedRevisionKey)
			receipt.EstablishedPin = copyPlanningPin(pin)
			verifiedNonCommit = disposition == brokercontracts.PlanningStoreDispositionNotCommitted
		}
	}
	var identity *string
	if record.Plan == nil && brokercontracts.PlanningAdmissionEnabled() {
		value, err := brokercontracts.PlanningRecordIdentity(caller, pin, *record)
		if err != nil {
			return nil, err
		}
		receipt.PayloadIdentity = &value
		receipt.AcceptedStateIdentity = &value
		if record.Closed {
			receipt.AcceptedPhase = brokercontracts.AcceptedPlanningReadPhaseClosed
		}
	}
	if record.Plan != nil && len(record.Plan.Tasks) != 0 {
		acceptedIdentity, err := brokercontracts.PlanningSavePayloadIdentity(caller, pin, *record)
		if err == nil {
			identity = &acceptedIdentity
			receipt.PayloadIdentity = copyPlanningPin(identity)
		}
	}

	fenced := result.PlanningSaveRead != nil && result.PlanningSaveRead.CurrentCheckpoint != nil
	if !record.Closed {
		if fenced && !verifiedNonCommit {
			// An unresolved fence with an unknown pin has no admitted owner identity yet.
		} else if len(record.UnresolvedSelections) != 0 {
			receipt.AcceptedPhase = brokercontracts.AcceptedPlanningReadPhaseAwaitingCorrection
		} else if identity == nil {
			receipt.AcceptedPhase = brokercontracts.AcceptedPlanningReadPhaseAwaitingRules
		} else {
			receipt.AcceptedPhase = brokercontracts.AcceptedPlanningReadPhaseAwaitingSave
			receipt.AcceptedStateIdentity = copyPlanningPin(identity)
		}
	} else if storeReceipt != nil && application != nil && checkpoint != nil {
		disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(fence.Original, storeReceipt)
		if err == nil && disposition == brokercontracts.PlanningStoreDispositionCommitted &&
			validPlanningSettlementApplication(application, *checkpoint, storeReceipt, record, disposition, publication) {
			receipt.AcceptedPhase = brokercontracts.AcceptedPlanningReadPhaseClosed
			receipt.AcceptedStateIdentity = copyPlanningPin(identity)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}

func copyPlanningPin(pin *string) *string {
	if pin == nil {
		return nil
	}
	value := *pin
	return &value
}

func readPlanningSave(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, query brokercontracts.PlanningSaveRead) (*brokercontracts.PlanningSaveReadReceipt, *brokercontracts.RequestEvidence, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	result := &brokercontracts.PlanningSaveReadReceipt{Query: query}
	var planning *brokercontracts.RequestEvidence
	fence, _, err := loadPlanningSaveFence(ctx, tx, caller, query.Original.PlanningRequestId)
	if err != nil {
		return nil, nil, err
	}
	if fence != nil && brokercontracts.SamePlanningSaveExchange(fence.Original, query.Original) {
		checkpoint, _, err := loadPlanningSaveCheckpoint(ctx, tx, caller, query.Original.EffectId)
		if err != nil {
			return nil, nil, err
		}
		if checkpoint != nil && validStoredCheckpoint(*checkpoint, query.Original) {
			planning, _, err = loadPlanningRecord(ctx, tx, caller, query.Original.PlanningRequestId)
			if err != nil {
				return nil, nil, err
			}
			result.CurrentCheckpoint = checkpoint
			receipt, _, err := loadPlanningSaveReceipt(ctx, tx, caller, query.Original.EffectId)
			if err != nil {
				return nil, nil, err
			}
			if validStoredReceipt(query.Original, receipt) {
				result.OriginalReceipt = receipt
				publication, _, err := loadPlanningSavePublication(ctx, tx, caller, query.Original.EffectId)
				if err != nil {
					return nil, nil, err
				}
				if _, verified := verifiedPlanningPublicationIdentity(query.Original, receipt, planning, publication); verified {
					result.RetainedPublication = publication
				}
				application, _, err := loadPlanningSaveApplication(ctx, tx, caller, query.Original.EffectId)
				if err != nil {
					return nil, nil, err
				}
				disposition, _ := brokercontracts.VerifiedPlanningStoreOutcome(query.Original, receipt)
				if validPlanningSettlementApplication(application, *checkpoint, receipt, planning, disposition, publication) {
					result.OwnerApplication = application
				}
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return result, planning, nil
}

func loadPlanningSaveFence(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, requestID string) (*planningSaveFence, []byte, error) {
	return loadScopedRecord[planningSaveFence](ctx, query, caller, planningSaveFenceRecord, requestID)
}

func loadPlanningSaveCheckpoint(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, effectID string) (*brokercontracts.PlanningSaveCheckpoint, []byte, error) {
	return loadScopedRecord[brokercontracts.PlanningSaveCheckpoint](ctx, query, caller, planningSaveCheckpointRecord, effectID)
}

func loadPlanningSaveReceipt(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, effectID string) (*brokercontracts.StoreReceipt, []byte, error) {
	return loadScopedRecord[brokercontracts.StoreReceipt](ctx, query, caller, planningSaveReceiptRecord, effectID)
}

func loadPlanningSaveApplication(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, effectID string) (*brokercontracts.PlanningSaveApplicationReceipt, []byte, error) {
	return loadScopedRecord[brokercontracts.PlanningSaveApplicationReceipt](ctx, query, caller, planningSaveApplicationRecord, effectID)
}

func loadPlanningSavePublication(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, effectID string) (*brokercontracts.PlanningReplyPublicationEvidence, []byte, error) {
	return loadScopedRecord[brokercontracts.PlanningReplyPublicationEvidence](ctx, query, caller, planningSavePublicationRecord, effectID)
}

func loadPlanningRecord(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, requestID string) (*brokercontracts.RequestEvidence, []byte, error) {
	return loadScopedRecord[brokercontracts.RequestEvidence](ctx, query, caller, planningRecord, requestID)
}

func loadScopedRecord[T any](ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, kind, key string) (*T, []byte, error) {
	var payload []byte
	err := query.QueryRowContext(ctx, `SELECT payload FROM project_records
		WHERE project_id = ? AND principal_id = ? AND role = ? AND record_type = ? AND record_key = ?`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), kind, key).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	value, err := decode[T](payload)
	if err != nil {
		return nil, nil, err
	}
	return &value, payload, nil
}

func insertRecordTx(ctx context.Context, tx *sql.Tx, caller sysengcontracts.AuthenticatedCaller, kind, key string, value any) error {
	payload, err := encode(value)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id, principal_id, role, record_type, record_key, payload)
		VALUES (?, ?, ?, ?, ?, ?)`, caller.ProjectId, caller.PrincipalId, string(caller.Role), kind, key, payload)
	return err
}

func replaceRecordTx(ctx context.Context, tx *sql.Tx, caller sysengcontracts.AuthenticatedCaller, kind, key string, previous []byte, value any) error {
	payload, err := encode(value)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE project_records SET payload = ?
		WHERE project_id = ? AND principal_id = ? AND role = ? AND record_type = ? AND record_key = ? AND payload = ?`,
		payload, caller.ProjectId, caller.PrincipalId, string(caller.Role), kind, key, previous)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return errors.New("project record changed during compare-and-set")
	}
	return nil
}

func recordExists(ctx context.Context, query rowQuerier, caller sysengcontracts.AuthenticatedCaller, kind, key string) (bool, error) {
	var exists int
	err := query.QueryRowContext(ctx, `SELECT 1 FROM project_records
		WHERE project_id = ? AND principal_id = ? AND role = ? AND record_type = ? AND record_key = ?`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), kind, key).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
