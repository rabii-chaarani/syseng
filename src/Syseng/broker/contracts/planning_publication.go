package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
)

// VerifiedPlanningPublication identifies the observed caller delivery only when
// the independently read record and receipt verify the exact original plan.
func VerifiedPlanningPublication(original PlanningSaveExchange, receipt *StoreReceipt, record *RequestEvidence, publication *PlanningReplyPublicationEvidence) (string, error) {
	disposition, err := VerifiedPlanningStoreOutcome(original, receipt)
	if err != nil || disposition != PlanningStoreDispositionCommitted ||
		record == nil || !record.Closed || record.RequestId != original.PlanningRequestId ||
		record.CallerId != original.Caller.PrincipalId || publication == nil ||
		!SamePlanningSaveExchange(original, publication.Saved) ||
		!publication.DeliveredToAdmittedCaller || publication.DeliveredRequestId != original.PlanningRequestId ||
		publication.StoreReceiptId != receipt.PlanningResult.ReceiptId ||
		publication.AcceptedStateIdentity != original.PayloadId {
		return "", errors.New("planning publication does not match the original committed save")
	}
	storedIdentity, err := PlanningSavePayloadIdentity(original.Caller, original.PinnedRevisionKey, *record)
	if err != nil || storedIdentity != original.PayloadId {
		return "", errors.New("the durable record does not match the original completed plan")
	}
	delivered := *record
	delivered.Plan = publication.DeliveredPlan
	deliveredIdentity, err := PlanningSavePayloadIdentity(original.Caller, original.PinnedRevisionKey, delivered)
	if err != nil || deliveredIdentity != storedIdentity {
		return "", errors.New("the delivered plan does not match the durable completed plan")
	}
	tuple := []any{
		"syseng-plan-publication-v1",
		[]string{original.Exchange.InvocationId, original.Exchange.RequestId},
		[]string{original.Caller.ProjectId, original.Caller.PrincipalId, string(original.Caller.Role)},
		original.EffectId, original.PlanningRequestId, original.PayloadId, original.PinnedRevisionKey,
		publication.StoreReceiptId, publication.AcceptedStateIdentity, publication.DeliveredRequestId,
	}
	if !validPlanningPayloadUTF8(tuple) {
		return "", errors.New("planning publication contains invalid UTF-8")
	}
	payload, err := json.Marshal(tuple)
	if err != nil {
		return "", err
	}
	identity := sha256.Sum256(payload)
	return hex.EncodeToString(identity[:]), nil
}
