package verification_test

import (
	"context"
	"slices"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05SourceGenerationOwnerRejectsWrongUseCaseReadFailureReceipt(t *testing.T) {
	dispatch, _ := uc05SelectionReadFailureDispatch("gateway-invocation-51", "Go")
	dispatch.DesignReviewReadFailure = &brokercontracts.ModelSelectionReadFailure{
		Scope:  brokercontracts.EvidenceScope{ProjectId: dispatch.Caller.ProjectId, SnapshotId: "snapshot-42"},
		Reason: "design review selection read failed",
	}
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := startUC05Owner(ctx, ports, allocator)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("owner accepted a UC07 receipt on a UC05 dispatch")
		}
	case request := <-ports.modelRequests:
		cancel()
		<-done
		t.Fatalf("wrong receipt caused a model request: %#v", request)
	case request := <-ports.repositoryRequest:
		cancel()
		<-done
		t.Fatalf("wrong receipt caused a repository request: %#v", request)
	case staged := <-ports.staged:
		cancel()
		<-done
		t.Fatalf("wrong receipt caused a staged reply: %#v", staged)
	case <-time.After(5 * time.Second):
		cancel()
		<-done
		t.Fatal("owner did not reject the wrong selection receipt")
	}
	if len(ports.modelRequests) != 0 || len(ports.repositoryRequest) != 0 || len(ports.staged) != 0 || len(allocator.issued) != 0 {
		t.Fatalf("wrong receipt caused downstream work: model=%d repository=%d staged=%d exchanges=%#v", len(ports.modelRequests), len(ports.repositoryRequest), len(ports.staged), allocator.issued)
	}
}

func TestUC05SourceGenerationOwnerReportsUnreadableModelAcrossBackends(t *testing.T) {
	for _, language := range []string{"Rust", "TypeScript", "JavaScript", "unknown"} {
		t.Run(language, func(t *testing.T) {
			dispatch, _ := uc05SelectionReadFailureDispatch("gateway-invocation-55", language)
			ports := newUC05OwnerPorts()
			ports.dispatch <- dispatch
			allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
			if err := uc05Receive(t, startUC05Owner(t.Context(), ports, allocator)); err != nil {
				t.Fatal(err)
			}
			reply := assertUC05Publication(t, dispatch.InvocationId, uc05Receive(t, ports.staged))
			want := []string{"unreadable model"}
			if language == "unknown" {
				want = append(want, "unusable target language")
			}
			if len(reply.Files) != 0 || len(reply.ReturnedFiles) != 0 || reply.ReplyLanguage != nil || !slices.Equal(reply.Blockers, want) {
				t.Fatalf("unreadable %s reply = %#v, want blockers %v and no files", language, reply, want)
			}
			if len(allocator.issued) != 0 || len(ports.modelRequests) != 0 || len(ports.repositoryRequest) != 0 {
				t.Fatalf("unreadable selection started provider work: exchanges=%v model=%d repository=%d", allocator.issued, len(ports.modelRequests), len(ports.repositoryRequest))
			}
		})
	}
}

func TestUC05SourceGenerationOwnerNeedsNoInspectionPortForVerifiedFailure(t *testing.T) {
	dispatch, _ := uc05SelectionReadFailureDispatch("gateway-invocation-no-inspection", "Go")
	ports := newUC05OwnerPorts()
	ports.port.ModelRequest, ports.port.ModelEvidence = nil, nil
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	if err := uc05Receive(t, startUC05Owner(t.Context(), ports, allocator)); err != nil {
		t.Fatalf("verified selection failure depended on the inspection port: %v", err)
	}
	reply := assertUC05Publication(t, dispatch.InvocationId, uc05Receive(t, ports.staged))
	if len(reply.Blockers) != 1 || reply.Blockers[0] != "unreadable model" ||
		len(reply.Files) != 0 || len(allocator.issued) != 0 || len(ports.repositoryRequest) != 0 {
		t.Fatalf("unexpected blocked-stage reply or further evidence request: %+v", reply)
	}
}

func TestUC05SourceGenerationOwnerRejectsMatchingButNoncanonicalEntries(t *testing.T) {
	for _, entry := range []string{"../system_model.sysml", "model/./system_model.sysml", "/model/system_model.sysml", "SysengModel::Syseng"} {
		t.Run(entry, func(t *testing.T) {
			dispatch, request := uc05SelectionReadFailureDispatch("gateway-invocation-noncanonical", "Go")
			request.Model.ModelEntry = entry
			dispatch.SourceGenerationSelectionReadFailure.ModelEntry = entry
			ports := newUC05OwnerPorts()
			ports.dispatch <- dispatch
			allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
			if err := uc05Receive(t, startUC05Owner(t.Context(), ports, allocator)); err == nil {
				t.Fatal("owner accepted a noncanonical file even though both entry fields matched")
			}
			if len(ports.staged) != 0 || len(ports.modelRequests) != 0 || len(ports.repositoryRequest) != 0 || len(allocator.issued) != 0 {
				t.Fatal("rejected path caused downstream work")
			}
		})
	}
}

func TestUC05SourceGenerationOwnerRejectsBlankSelectionFailureIdentity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*brokercontracts.WorkflowDispatch)
	}{
		{"blank invocation", func(dispatch *brokercontracts.WorkflowDispatch) {
			dispatch.InvocationId = " "
			dispatch.SourceGenerationSelectionReadFailure.Exchange.InvocationId = " "
		}},
		{"blank request", func(dispatch *brokercontracts.WorkflowDispatch) {
			dispatch.SourceGenerationSelectionReadFailure.Exchange.RequestId = " "
		}},
		{"blank principal", func(dispatch *brokercontracts.WorkflowDispatch) {
			dispatch.Caller.PrincipalId = " "
			dispatch.Attempt.Caller = dispatch.Caller
		}},
		{"matching blank project", func(dispatch *brokercontracts.WorkflowDispatch) {
			dispatch.Caller.ProjectId = " "
			dispatch.Attempt.Caller = dispatch.Caller
			dispatch.SourceGenerationSelectionReadFailure.Observation.Scope.ProjectId = " "
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatch, _ := uc05SelectionReadFailureDispatch("gateway-invocation-blank-control", "Go")
			tc.change(&dispatch)
			ports := newUC05OwnerPorts()
			ports.dispatch <- dispatch
			allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
			if err := uc05Receive(t, startUC05Owner(t.Context(), ports, allocator)); err == nil {
				t.Fatal("owner accepted a blank selection failure identity")
			}
			if len(ports.staged) != 0 || len(allocator.issued) != 0 {
				t.Fatal("blank identity caused downstream work")
			}
		})
	}
}
