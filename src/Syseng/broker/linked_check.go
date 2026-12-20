package broker

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	runner "github.com/rabii-chaarani/syseng/src/Syseng/broker/testRunner"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// NewLinkedCheckHandler connects one trusted registration to protected engineer ingress.
func NewLinkedCheckHandler(enabled bool, check gateway.LinkedCheck) func(context.Context, api.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
	check.Target.Functions = slices.Clone(check.Target.Functions)
	return func(ctx context.Context, caller api.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		if !enabled || ctx == nil {
			return nil, errors.New("linked verification unavailable")
		}
		admission, err := check.Admit(ctx, caller, payload)
		if err != nil {
			return nil, err
		}
		lanes := NewConnections()
		run, stop := context.WithCancel(ctx)
		var workers sync.WaitGroup
		defer func() { stop(); workers.Wait() }()
		done := make(chan error, 1)
		workers.Go(func() { done <- admission.RunOwner(run, lanes.SysengBrokerModelReviewAndExecutionWork) })
		workers.Go(func() { runner.Run(run, lanes.SysengBrokerTestRunnerExecute, admission.Execute) })
		reply, err := admission.Exchange(run, lanes.SysengBrokerGatewayReview, lanes.SysengBrokerGatewayChecks, done)
		if err != nil {
			return nil, err
		}
		return json.Marshal(reply)
	}
}
