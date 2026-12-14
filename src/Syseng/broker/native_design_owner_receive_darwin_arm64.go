package broker

import (
	"context"
	"encoding/json"
	"os"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
)

func receiveOpeningDesign(ctx context.Context, port brokercontracts.WorkflowDispatchPort, failed chan<- error, admitted *gateway.SourcePublication, managed *gateway.ManagedFirstUse, settled chan<- string) {
	select {
	case <-ctx.Done():
	case dispatch := <-port.Dispatch:
		staged, trace, err := designcontrol.OpeningDesign(ctx, dispatch)
		if err == nil {
			var state string
			staged, state, err = continueFirstNeeds(ctx, dispatch, admitted, managed, staged, trace)
			settled <- state
		}
		if err != nil {
			failed <- err
			return
		}
		_ = json.NewEncoder(os.Stderr).Encode(map[string]string{
			"sysengNativeDesign": "owner settled", "invocationId": dispatch.InvocationId,
			"attemptId": dispatch.Attempt.AttemptId, "operation": dispatch.Attempt.Operation,
			"fingerprint": *dispatch.Attempt.RequestFingerprint, "project": dispatch.Caller.ProjectId,
			"principal": dispatch.Caller.PrincipalId, "role": string(dispatch.Caller.Role),
			"initialState": trace.InitialState, "finalState": trace.FinalState,
			"captureAction": trace.CaptureAction, "orderAction": trace.OrderAction,
		})
		select {
		case <-ctx.Done():
		case port.Staged <- staged:
		}
	}
}
