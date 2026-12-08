package broker

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// NewEngineerUC08WorkflowHandler connects the fixed scenario request to the
// protected engineer workflow channel. The gateway controls opt-in.
func NewEngineerUC08WorkflowHandler(admit func(context.Context, json.RawMessage) (contracts.ScenarioExerciseReply, error)) func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
	return func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		if admit == nil {
			return nil, errors.New("UC08 admission handler is unavailable")
		}
		request, cancel, err := engineeradmission.BindScenario(ctx, caller, payload)
		if err != nil {
			return nil, err
		}
		defer cancel()
		reply, err := admit(request, payload)
		if err != nil {
			return nil, err
		}
		return json.Marshal(reply)
	}
}
