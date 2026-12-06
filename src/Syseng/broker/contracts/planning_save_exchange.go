package contracts

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func PlanningSaveReceiptsEnabled() bool {
	return os.Getenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS") == "1"
}

func SamePlanningSaveExchange(left, right PlanningSaveExchange) bool {
	return left.Exchange == right.Exchange && left.Caller == right.Caller &&
		left.EffectId == right.EffectId && left.PlanningRequestId == right.PlanningRequestId &&
		left.PayloadId == right.PayloadId && samePlanningPin(left.PinnedRevisionKey, right.PinnedRevisionKey)
}

func samePlanningPin(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func PlanningCheckpointIdentity(checkpoint PlanningSaveCheckpoint) (string, error) {
	ownerBytes, err := base64.StdEncoding.Strict().DecodeString(checkpoint.OwnerContextBase64)
	if err != nil || !utf8.Valid(ownerBytes) || !json.Valid(ownerBytes) ||
		base64.StdEncoding.EncodeToString(ownerBytes) != checkpoint.OwnerContextBase64 {
		return "", errors.New("invalid planning checkpoint context")
	}
	payload, err := json.Marshal([]any{
		"syseng-planning-checkpoint-v1", checkpoint.Original, checkpoint.OwnerContextBase64,
		checkpoint.Queued, checkpoint.QueuedDispatches,
	})
	if err != nil {
		return "", err
	}
	identity := sha256.Sum256(payload)
	return hex.EncodeToString(identity[:]), nil
}

// VerifiedPlanningStoreOutcome attributes a definitive store result and
// preserves the original diagnostic text for a confirmed non-commit.
func VerifiedPlanningStoreOutcome(expected PlanningSaveExchange, receipt *StoreReceipt) (PlanningStoreDisposition, error) {
	if receipt == nil || receipt.PlanningResult == nil {
		return PlanningStoreDispositionUnresolved, errors.New("planning store receipt is unavailable")
	}
	result := receipt.PlanningResult
	if result.ReceiptId == "" || !SamePlanningSaveExchange(result.Saved, expected) {
		return PlanningStoreDispositionUnresolved, errors.New("planning store receipt does not match the save")
	}
	switch result.Disposition {
	case PlanningStoreDispositionCommitted:
		if receipt.Committed && receipt.Blocker == nil && result.DiagnosticBytesBase64 == nil {
			return result.Disposition, nil
		}
	case PlanningStoreDispositionNotCommitted:
		if !receipt.Committed && receipt.Blocker != nil && result.DiagnosticBytesBase64 != nil {
			raw, err := base64.StdEncoding.Strict().DecodeString(*result.DiagnosticBytesBase64)
			if err == nil && base64.StdEncoding.EncodeToString(raw) == *result.DiagnosticBytesBase64 &&
				utf8.Valid(raw) && string(raw) == *receipt.Blocker &&
				strings.ContainsFunc(string(raw), func(r rune) bool { return unicode.IsGraphic(r) && !unicode.IsSpace(r) }) {
				return result.Disposition, nil
			}
		}
	}
	return PlanningStoreDispositionUnresolved, errors.New("planning store outcome is unverified")
}

func PlanningQueueDispositionIdentity(receipt PlanningSaveApplicationReceipt) (string, error) {
	payload, err := json.Marshal([]any{receipt.PendingRetries, receipt.RefusedRetries})
	if err != nil {
		return "", err
	}
	identity := sha256.Sum256(payload)
	return hex.EncodeToString(identity[:]), nil
}

func PlanningQueueMatchesApplication(checkpoint PlanningSaveCheckpoint, application PlanningSaveApplicationReceipt, disposition PlanningStoreDisposition) bool {
	switch disposition {
	case PlanningStoreDispositionCommitted:
		if len(application.PendingRetries) != 0 || len(application.RefusedRetries) != len(checkpoint.Queued) {
			return false
		}
		for i, queued := range checkpoint.Queued {
			refusal := application.RefusedRetries[i]
			if refusal.InvocationId != queued.InvocationId || refusal.RequestIdentity != queued.RequestIdentity ||
				refusal.Recipient != queued.AuthenticatedCaller {
				return false
			}
		}
		return true
	case PlanningStoreDispositionNotCommitted:
		return len(application.RefusedRetries) == 0 && slices.Equal(application.PendingRetries, checkpoint.Queued)
	default:
		return false
	}
}
