package engineeradmission

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"errors"
	"strings"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ConsumeVerification claims a single protected engineer delivery before lookup.
func ConsumeVerification(ctx context.Context, caller api.AuthenticatedCaller, payload []byte) (api.VerifyLinkedBehaviour, context.Context, error) {
	call, lifetime, err := ConsumeReview[api.VerifyLinkedBehaviour](ctx, caller, payload)
	if err != nil {
		return call, nil, err
	}
	for _, field := range []string{call.Model.SnapshotKey, call.Model.ModelEntry, call.Repository.SnapshotKey, call.Behaviour, call.CaseId} {
		if strings.TrimSpace(field) == "" {
			return call, nil, errors.New("incomplete linked verification selection")
		}
	}
	return call, lifetime, nil
}

// ConsumeReview binds one strictly decoded operation to the protected peer's delivery.
func ConsumeReview[T api.ReviewDesign | api.TraceCorrespondences | api.VerifyLinkedBehaviour](ctx context.Context, caller api.AuthenticatedCaller, payload []byte) (T, context.Context, error) {
	var call T
	source, ok := ctx.Value(ingressKey{}).(*ingress)
	if !ok || source == nil || source.lifetime.Err() != nil || caller != source.caller || caller.Role != api.CallerRoleEngineer ||
		strings.TrimSpace(caller.PrincipalId) == "" || strings.TrimSpace(caller.ProjectId) == "" ||
		!bytes.Equal(payload, source.payload) || !source.consumed.CompareAndSwap(false, true) {
		return call, nil, errors.New("operation requires verified engineer ingress")
	}
	if err := json.Unmarshal(source.payload, &call, json.RejectUnknownMembers(true)); err != nil {
		return call, nil, err
	}
	return call, source.lifetime, nil
}
