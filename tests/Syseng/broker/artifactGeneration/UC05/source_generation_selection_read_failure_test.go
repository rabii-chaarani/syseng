package verification_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func uc05SelectionReadFailureDispatch(invocationID, language string) (brokercontracts.WorkflowDispatch, *sysengcontracts.GenerateSource) {
	bound := uc05BoundSelection()
	request := &sysengcontracts.GenerateSource{
		Model:          sysengcontracts.ModelSelection{SnapshotKey: "requested-snapshot-key", ModelEntry: "model/system_model.sysml"},
		TargetLanguage: language,
	}
	dispatch := uc05Dispatch(invocationID, language, bound, nil)
	dispatch.Request = request
	dispatch.ModelEvidenceSelection = nil
	fingerprint := "request-fingerprint-kept"
	dispatch.Attempt = &sysengcontracts.AgentAttempt{
		Caller: dispatch.Caller, AttemptId: "host-attempt-23", RequestFingerprint: &fingerprint,
	}
	dispatch.SourceGenerationSelectionReadFailure = &brokercontracts.SourceGenerationSelectionReadFailure{
		Exchange:   brokercontracts.EvidenceExchange{InvocationId: invocationID, RequestId: "gateway-read-19"},
		ModelEntry: request.Model.ModelEntry,
		Observation: brokercontracts.ModelSelectionReadFailure{
			Scope:  brokercontracts.EvidenceScope{ProjectId: dispatch.Caller.ProjectId, SnapshotId: "snapshot-42"},
			Reason: "selected model entry could not be read",
		},
	}
	return dispatch, request
}

func TestUC05SourceGenerationOwnerStagesTrustedSelectionReadFailure(t *testing.T) {
	for _, test := range []struct {
		name     string
		language string
		blockers modelvalue.List[string]
	}{
		{name: "Go unreadable only", language: "Go", blockers: modelvalue.List[string]{"unreadable model"}},
		{name: "unsupported language also blocked", language: "Python", blockers: modelvalue.List[string]{"unreadable model", "unusable target language"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dispatch, request := uc05SelectionReadFailureDispatch("gateway-invocation-31", test.language)
			wantRequest := *request
			wantFingerprint := *dispatch.Attempt.RequestFingerprint
			if dispatch.Attempt.AttemptId == dispatch.InvocationId {
				t.Fatal("fixture must distinguish the gateway invocation from the host attempt")
			}
			ports := newUC05OwnerPorts()
			ports.dispatch <- dispatch
			allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
			if err := uc05Receive(t, startUC05Owner(t.Context(), ports, allocator)); err != nil {
				t.Fatalf("owner refused trusted selection-read-failure dispatch: %v", err)
			}
			reply := assertUC05Publication(t, dispatch.InvocationId, uc05Receive(t, ports.staged))
			if len(reply.Files) != 0 || len(reply.ReturnedFiles) != 0 || !reflect.DeepEqual(reply.Blockers, test.blockers) {
				t.Fatalf("retained reply = %#v; want no emitted files and blockers %v", reply, test.blockers)
			}
			if len(allocator.issued) != 0 || len(ports.modelRequests) != 0 || len(ports.repositoryRequest) != 0 {
				t.Fatalf("selection failure allocated or requested further evidence: exchanges=%#v model=%d repository=%d", allocator.issued, len(ports.modelRequests), len(ports.repositoryRequest))
			}
			if !reflect.DeepEqual(*request, wantRequest) || *dispatch.Attempt.RequestFingerprint != wantFingerprint {
				t.Fatalf("owner rewrote the admitted request or fingerprint: request=%#v attempt=%#v", *request, dispatch.Attempt)
			}
		})
	}
}

func TestUC05SourceGenerationOwnerRejectsInvalidSelectionReadFailure(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*brokercontracts.WorkflowDispatch, *sysengcontracts.GenerateSource)
	}{
		{name: "both alternatives", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			bound := uc05BoundSelection()
			dispatch.ModelEvidenceSelection = &bound
		}},
		{name: "missing alternatives", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure = nil
		}},
		{name: "wrong invocation", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure.Exchange.InvocationId = "another-invocation"
		}},
		{name: "empty invocation", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.InvocationId = ""
		}},
		{name: "empty exchange request", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure.Exchange.RequestId = ""
		}},
		{name: "wrong project", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure.Observation.Scope.ProjectId = "another-project"
		}},
		{name: "missing snapshot scope", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure.Observation.Scope.SnapshotId = ""
		}},
		{name: "noncanonical requested entry", mutate: func(_ *brokercontracts.WorkflowDispatch, request *sysengcontracts.GenerateSource) {
			request.Model.ModelEntry = "Syseng"
		}},
		{name: "mismatched receipt entry", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure.ModelEntry = "SysengModel::Other"
		}},
		{name: "empty receipt entry", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure.ModelEntry = ""
		}},
		{name: "empty reason", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.SourceGenerationSelectionReadFailure.Observation.Reason = ""
		}},
		{name: "contradictory attempt caller", mutate: func(dispatch *brokercontracts.WorkflowDispatch, _ *sysengcontracts.GenerateSource) {
			dispatch.Attempt.Caller.ProjectId = "another-project"
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dispatch, request := uc05SelectionReadFailureDispatch("gateway-invocation-41", "Go")
			test.mutate(&dispatch, request)
			ports := newUC05OwnerPorts()
			ports.dispatch <- dispatch
			allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := startUC05Owner(ctx, ports, allocator)
			select {
			case err := <-done:
				if err == nil {
					t.Fatal("owner accepted an invalid selection-read-failure dispatch")
				}
			case request := <-ports.modelRequests:
				cancel()
				<-done
				t.Fatalf("invalid dispatch requested model evidence: %#v", request)
			case request := <-ports.repositoryRequest:
				cancel()
				<-done
				t.Fatalf("invalid dispatch requested repository evidence: %#v", request)
			case staged := <-ports.staged:
				cancel()
				<-done
				t.Fatalf("invalid dispatch staged a reply: %#v", staged)
			case <-time.After(5 * time.Second):
				cancel()
				<-done
				t.Fatal("owner did not reject invalid selection-read-failure dispatch")
			}
			if len(ports.modelRequests) != 0 || len(ports.repositoryRequest) != 0 || len(ports.staged) != 0 || len(allocator.issued) != 0 {
				t.Fatalf("invalid dispatch caused downstream work: model=%d repository=%d staged=%d exchanges=%#v", len(ports.modelRequests), len(ports.repositoryRequest), len(ports.staged), allocator.issued)
			}
		})
	}
}
