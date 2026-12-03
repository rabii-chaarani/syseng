package verification_test

import (
	"context"
	"errors"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC15RetryUsesItsOwnPolicyAfterCanceledRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	first := agentAttempt("canceled", "syseng")
	retry := agentAttempt("retry", "syseng")
	firstHost, firstReports := hostForAttempt(first)
	retryHost, retryReports := hostForAttempt(retry)
	selections := make(chan *brokercontracts.RecordSelection, 2)
	policies := make(chan *brokercontracts.ProjectRecordsResult, 2)
	gateway := &operationgateway.OperationGateway{
		Records:       brokercontracts.ProjectRecordsPortPeer{Selection: selections, Records: policies},
		BindAgentCall: bindFixtureAgentCall,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}

	firstCtx, cancelFirst := context.WithCancel(ctx)
	firstDone := make(chan error, 1)
	go func() { firstDone <- gateway.HandleAttempt(firstCtx, firstHost, agentDispatch(first), nil) }()
	select {
	case selection := <-selections:
		assertPolicySelection(t, selection, first)
	case <-ctx.Done():
		t.Fatal("first attempt did not request policy")
	}
	cancelFirst()
	select {
	case err := <-firstDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled attempt returned %v", err)
		}
	case <-ctx.Done():
		t.Fatal("first attempt did not honor cancellation")
	}
	if len(firstReports) != 0 {
		t.Fatal("canceled attempt unexpectedly reported a result")
	}

	oldPolicy, retryPolicy := storedPolicy(first, true), storedPolicy(retry, true)
	policies <- &brokercontracts.ProjectRecordsResult{Policy: &oldPolicy}
	retryDone := make(chan error, 1)
	go func() { retryDone <- gateway.HandleAttempt(ctx, retryHost, agentDispatch(retry), nil) }()
	select {
	case selection := <-selections:
		assertPolicySelection(t, selection, retry)
	case <-ctx.Done():
		t.Fatal("retry did not request policy after draining the canceled reply")
	}
	policies <- &brokercontracts.ProjectRecordsResult{Policy: &retryPolicy}
	select {
	case err := <-retryDone:
		if err != nil {
			t.Fatalf("retry returned %v", err)
		}
	case <-ctx.Done():
		t.Fatal("retry did not finish")
	}
	select {
	case report := <-retryReports:
		if report.AttemptId != retry.AttemptId || report.Decision != "passed" {
			t.Fatalf("retry report = %#v, want passed under the retry's policy", report)
		}
	case <-ctx.Done():
		t.Fatal("retry did not report its outcome")
	}
	if len(policies) != 0 || len(retryReports) != 0 {
		t.Fatal("the gateway retained a policy reply or report from the canceled exchange")
	}
}

func TestUC15QueuedAttemptCanCancelWhilePeerIsUnavailable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	active := agentAttempt("active", "syseng")
	queued := agentAttempt("queued", "syseng")
	activeHost, activeReports := hostForAttempt(active)
	queuedObserved := make(chan contracts.AgentAttempt)
	queuedReports := make(chan contracts.AttemptReport, 1)
	queuedHost := contracts.HostObservationPort{Observed: queuedObserved, Report: queuedReports}
	selections := make(chan *brokercontracts.RecordSelection, 2)
	policies := make(chan *brokercontracts.ProjectRecordsResult, 1)
	gateway := &operationgateway.OperationGateway{
		Records:       brokercontracts.ProjectRecordsPortPeer{Selection: selections, Records: policies},
		BindAgentCall: bindFixtureAgentCall,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}

	activeDone := make(chan error, 1)
	go func() { activeDone <- gateway.HandleAttempt(ctx, activeHost, agentDispatch(active), nil) }()
	select {
	case selection := <-selections:
		assertPolicySelection(t, selection, active)
	case <-ctx.Done():
		t.Fatal("active attempt did not request policy")
	}

	queuedCtx, cancelQueued := context.WithCancel(ctx)
	queuedDone := make(chan error, 1)
	go func() { queuedDone <- gateway.HandleAttempt(queuedCtx, queuedHost, agentDispatch(queued), nil) }()
	select {
	case queuedObserved <- queued:
	case <-ctx.Done():
		t.Fatal("queued attempt did not read its own host observation")
	}
	cancelQueued()
	select {
	case err := <-queuedDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("queued attempt returned %v", err)
		}
	case <-ctx.Done():
		t.Fatal("queued attempt did not cancel while waiting for serialized admission")
	}
	select {
	case err := <-activeDone:
		t.Fatalf("active attempt returned before its policy peer replied: %v", err)
	default:
	}

	policy := storedPolicy(active, true)
	policies <- &brokercontracts.ProjectRecordsResult{Policy: &policy}
	select {
	case err := <-activeDone:
		if err != nil {
			t.Fatalf("active attempt returned %v", err)
		}
	case <-ctx.Done():
		t.Fatal("active attempt did not finish after the policy reply")
	}
	select {
	case report := <-activeReports:
		if report.AttemptId != active.AttemptId || report.Decision != "passed" {
			t.Fatalf("active report = %#v, want a pass for the active attempt", report)
		}
	case <-ctx.Done():
		t.Fatal("active attempt did not report its outcome")
	}
	if len(selections) != 0 || len(queuedReports) != 0 {
		t.Fatal("canceled queued attempt requested policy or received a report")
	}
}

func TestUC15ReorderedHostObservationsStayPairedAcrossOneGateway(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	first := agentAttempt("first", "syseng")
	second := agentAttempt("second", "syseng")
	firstObserved := make(chan contracts.AgentAttempt)
	firstReports := make(chan contracts.AttemptReport, 1)
	firstHost := contracts.HostObservationPort{Observed: firstObserved, Report: firstReports}
	secondHost, secondReports := hostForAttempt(second)
	selections := make(chan *brokercontracts.RecordSelection, 2)
	policies := make(chan *brokercontracts.ProjectRecordsResult, 2)
	gateway := &operationgateway.OperationGateway{
		Records:       brokercontracts.ProjectRecordsPortPeer{Selection: selections, Records: policies},
		BindAgentCall: bindFixtureAgentCall,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}

	firstDone := make(chan error, 1)
	go func() { firstDone <- gateway.HandleAttempt(ctx, firstHost, agentDispatch(first), nil) }()
	secondDone := make(chan error, 1)
	go func() { secondDone <- gateway.HandleAttempt(ctx, secondHost, agentDispatch(second), nil) }()
	select {
	case selection := <-selections:
		assertPolicySelection(t, selection, second)
	case <-ctx.Done():
		t.Fatal("later host observation did not reach the policy peer first")
	}

	select {
	case firstObserved <- first:
	case <-ctx.Done():
		t.Fatal("first invocation did not receive its own host observation")
	}
	secondPolicy := storedPolicy(second, true)
	policies <- &brokercontracts.ProjectRecordsResult{Policy: &secondPolicy}
	select {
	case err := <-secondDone:
		if err != nil {
			t.Fatalf("second invocation returned %v", err)
		}
	case <-ctx.Done():
		t.Fatal("second invocation did not finish")
	}
	select {
	case report := <-secondReports:
		if report.AttemptId != second.AttemptId || report.Decision != "passed" {
			t.Fatalf("second report = %#v, want a pass for the second attempt", report)
		}
	case <-ctx.Done():
		t.Fatal("second invocation did not report on its own host port")
	}

	select {
	case selection := <-selections:
		assertPolicySelection(t, selection, first)
	case <-ctx.Done():
		t.Fatal("first invocation did not proceed after the serialized policy exchange")
	}
	firstPolicy := storedPolicy(first, true)
	policies <- &brokercontracts.ProjectRecordsResult{Policy: &firstPolicy}
	select {
	case err := <-firstDone:
		if err != nil {
			t.Fatalf("first invocation returned %v", err)
		}
	case <-ctx.Done():
		t.Fatal("first invocation did not finish")
	}
	select {
	case report := <-firstReports:
		if report.AttemptId != first.AttemptId || report.Decision != "passed" {
			t.Fatalf("first report = %#v, want a pass for the first attempt", report)
		}
	case <-ctx.Done():
		t.Fatal("first invocation did not report on its own host port")
	}
}

func TestUC15ClosedPolicySelectionFailsClosed(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	attempt := agentAttempt("teardown", "syseng")
	host, reports := hostForAttempt(attempt)
	selections := make(chan *brokercontracts.RecordSelection)
	close(selections)
	gateway := &operationgateway.OperationGateway{
		Records:       brokercontracts.ProjectRecordsPortPeer{Selection: selections, Records: make(chan *brokercontracts.ProjectRecordsResult)},
		BindAgentCall: bindFixtureAgentCall,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}
	if err := gateway.HandleAttempt(ctx, host, agentDispatch(attempt), nil); err != nil {
		t.Fatalf("closed policy selection interrupted safe denial: %v", err)
	}
	select {
	case report := <-reports:
		if report.AttemptId != attempt.AttemptId || report.Decision != "applicable approved workflow unresolved" || len(report.EffectOutcomes) != 0 {
			t.Fatalf("closed policy selection did not fail closed: %#v", report)
		}
	case <-ctx.Done():
		t.Fatal("closed policy selection did not produce a denial report")
	}
}
