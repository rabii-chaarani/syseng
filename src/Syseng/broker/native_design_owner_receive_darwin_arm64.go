package broker

import (
	"context"
	"encoding/json"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"os"
)

func receiveOpeningDesign(ctx context.Context, port brokercontracts.WorkflowDispatchPort, failed chan<- error) {
	select {
	case <-ctx.Done():
	case dispatch := <-port.Dispatch:
		staged, initial, final, err := designcontrol.OpeningDesign(ctx, dispatch)
		if err != nil {
			failed <- err
			return
		}
		_ = json.NewEncoder(os.Stderr).Encode(map[string]string{
			"sysengNativeDesign": "owner settled", "invocationId": dispatch.InvocationId,
			"attemptId": dispatch.Attempt.AttemptId, "operation": dispatch.Attempt.Operation,
			"fingerprint": *dispatch.Attempt.RequestFingerprint, "project": dispatch.Caller.ProjectId,
			"principal": dispatch.Caller.PrincipalId, "role": string(dispatch.Caller.Role),
			"initialState": initial, "finalState": final,
		})
		select {
		case <-ctx.Done():
		case port.Staged <- staged:
		}
	}
}
