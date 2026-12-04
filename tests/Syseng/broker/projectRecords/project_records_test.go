package projectRecords_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	projectRecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const exchangeTimeout = 3 * time.Second

func projectRecordsPorts() (brokercontracts.ProjectRecordsPort, brokercontracts.ProjectRecordsPortPeer) {
	selection := make(chan *brokercontracts.RecordSelection)
	records := make(chan *brokercontracts.ProjectRecordsResult)
	update := make(chan *brokercontracts.ProjectRecordUpdate)
	commit := make(chan *brokercontracts.StoreReceipt)
	return brokercontracts.ProjectRecordsPort{
		Selection: selection, Records: records, Update: update, Commit: commit,
	}, brokercontracts.ProjectRecordsPortPeer{
		Selection: selection, Records: records, Update: update, Commit: commit,
	}
}

func startProjectRecords(t *testing.T, path string) (brokercontracts.ProjectRecordsPortPeer, func()) {
	t.Helper()
	access, peer := projectRecordsPorts()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- projectRecords.Run(ctx, path, access) }()
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("ProjectRecords.Run: %v", err)
			}
		case <-time.After(exchangeTimeout):
			t.Error("ProjectRecords.Run did not stop after cancellation")
		}
	}
	t.Cleanup(stop)
	return peer, stop
}

func send[T any](t *testing.T, channel chan<- T, value T) {
	t.Helper()
	timer := time.NewTimer(exchangeTimeout)
	defer timer.Stop()
	select {
	case channel <- value:
	case <-timer.C:
		t.Fatal("timed out sending to ProjectRecords port")
	}
}

func receive[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	timer := time.NewTimer(exchangeTimeout)
	defer timer.Stop()
	select {
	case value := <-channel:
		return value
	case <-timer.C:
		t.Fatal("timed out receiving from ProjectRecords port")
		var zero T
		return zero
	}
}

func readPlanningRecord(t *testing.T, peer brokercontracts.ProjectRecordsPortPeer, caller sysengcontracts.AuthenticatedCaller) *brokercontracts.ProjectRecordsResult {
	t.Helper()
	requestID := "request-1"
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, RequestId: &requestID})
	result := receive(t, peer.Records)
	if result == nil {
		t.Fatal("ProjectRecords returned no result")
	}
	return result
}

func TestPlanningRecordCommitIsAtomicAndScoped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	owner := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	outcome := "build is ready"
	plan := brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{
		SourceElement: "Build", ObservableOutcome: &outcome,
	}}}
	request := brokercontracts.RequestEvidence{
		RequestId: "request-1", CallerId: owner.PrincipalId, ModelRevision: "revision-1",
		ScenarioSelections: []string{"Build"}, Closed: true, Plan: &plan,
	}

	peer, stop := startProjectRecords(t, path)
	send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{Caller: owner, Planning: &request})
	receipt := receive(t, peer.Commit)
	if receipt == nil || !receipt.Committed || receipt.Blocker != nil {
		t.Fatalf("commit receipt = %+v, want committed without blocker", receipt)
	}
	result := readPlanningRecord(t, peer, owner)
	if result.Planning == nil || !reflect.DeepEqual(*result.Planning, request) {
		t.Fatalf("committed request/candidate = %+v, want %+v", result.Planning, request)
	}

	attacker := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-2", ProjectId: owner.ProjectId, Role: sysengcontracts.CallerRoleAgent,
	}
	replacementOutcome := "tampered candidate"
	replacement := request
	replacement.Plan = &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{
		SourceElement: "Build", ObservableOutcome: &replacementOutcome,
	}}}
	send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{Caller: attacker, Planning: &replacement})
	rejected := receive(t, peer.Commit)
	if rejected == nil || rejected.Committed || rejected.Blocker == nil {
		t.Fatalf("mismatched update receipt = %+v, want refused with blocker", rejected)
	}
	result = readPlanningRecord(t, peer, owner)
	if result.Planning == nil || !reflect.DeepEqual(*result.Planning, request) {
		t.Fatalf("refused update changed committed request/candidate: %+v", result.Planning)
	}
	stop()

	peer, _ = startProjectRecords(t, path)
	result = readPlanningRecord(t, peer, owner)
	if result.Planning == nil || !reflect.DeepEqual(*result.Planning, request) {
		t.Fatalf("reopened request/candidate = %+v, want %+v", result.Planning, request)
	}

	for _, scope := range []struct {
		name   string
		caller sysengcontracts.AuthenticatedCaller
	}{
		{"different principal", sysengcontracts.AuthenticatedCaller{
			PrincipalId: "agent-2", ProjectId: owner.ProjectId, Role: sysengcontracts.CallerRoleAgent,
		}},
		{"different project", sysengcontracts.AuthenticatedCaller{
			PrincipalId: owner.PrincipalId, ProjectId: "project-2", Role: sysengcontracts.CallerRoleAgent,
		}},
	} {
		t.Run(scope.name, func(t *testing.T) {
			if result := readPlanningRecord(t, peer, scope.caller); result.Planning != nil {
				t.Fatalf("out-of-scope caller received request %+v", result.Planning)
			}
		})
	}
}
