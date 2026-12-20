package gateway

import (
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (a *sourcePublicationAuthority) matchesFirstInterview(d bc.WorkflowDispatch) bool {
	call, ok := d.Request.(api.DesignCall)
	if !ok || call.NeedsInput == nil || a.attempt.Operation != observationwire.DesignOperation {
		return false
	}
	expected := bc.WorkflowDispatch{InvocationId: a.invocationID, Caller: a.attempt.Caller, Attempt: &a.attempt, Request: call}
	if !reflect.DeepEqual(d, expected) {
		return false
	}
	fp, err := observationwire.DesignFingerprint(call)
	return err == nil && a.attempt.RequestFingerprint != nil && fp == *a.attempt.RequestFingerprint
}
