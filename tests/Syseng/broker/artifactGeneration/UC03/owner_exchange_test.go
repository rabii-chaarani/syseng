package verification_test

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	artifactgeneration "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type uc03OwnerPorts struct {
	port          brokercontracts.WorkflowDispatchPort
	dispatch      chan brokercontracts.WorkflowDispatch
	modelRequests chan *brokercontracts.ModelEvidenceCall
	modelEvidence chan *brokercontracts.ModelEvidenceResult
	staged        chan *brokercontracts.StagedWorkflowResult
}

func newUC03OwnerPorts() uc03OwnerPorts {
	dispatch := make(chan brokercontracts.WorkflowDispatch, 1)
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall, 1)
	modelEvidence := make(chan *brokercontracts.ModelEvidenceResult, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	return uc03OwnerPorts{
		port: brokercontracts.WorkflowDispatchPort{
			Dispatch:      dispatch,
			ModelRequest:  modelRequests,
			ModelEvidence: modelEvidence,
			Staged:        staged,
		},
		dispatch:      dispatch,
		modelRequests: modelRequests,
		modelEvidence: modelEvidence,
		staged:        staged,
	}
}

func uc03Dispatch(invocationID string, intendedUse agcontracts.StructureUse) (brokercontracts.WorkflowDispatch, brokercontracts.BoundModelSelection, string) {
	selectionKey := "component:service"
	bound := brokercontracts.BoundModelSelection{
		Scope:      brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "snapshot-42"},
		ModelEntry: "model::System",
	}
	request := sysengcontracts.GenerateComponentStructure{
		Model:       sysengcontracts.ModelSelection{SnapshotKey: "caller-snapshot-key", ModelEntry: "caller-model-entry"},
		Selection:   &selectionKey,
		IntendedUse: intendedUse,
	}
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId:           invocationID,
		Request:                request,
		ModelEvidenceSelection: &bound,
	}
	dispatch.Caller.PrincipalId = "agent-1"
	dispatch.Caller.ProjectId = bound.Scope.ProjectId
	dispatch.Caller.Role = "agent"
	return dispatch, bound, selectionKey
}

func uc03Category(complete bool, entries ...string) brokercontracts.CategoryEvidence {
	members := make(modelvalue.List[string], len(entries))
	copy(members, entries)
	return brokercontracts.CategoryEvidence{Complete: complete, Entries: members}
}

func uc03Model(folders brokercontracts.CategoryEvidence) brokercontracts.SubmittedModel {
	return brokercontracts.SubmittedModel{
		Readable: true,
		Components: modelvalue.List[brokercontracts.ComponentEvidence]{
			{
				SelectionKey:  "component:service",
				Folders:       folders,
				Modules:       uc03Category(true, "module:service"),
				InternalParts: uc03Category(true, "part:store"),
				Interfaces:    uc03Category(true, "port:query"),
				Dependencies:  uc03Category(true, "type:record"),
			},
		},
	}
}

func uc03Evidence(scope brokercontracts.EvidenceScope, exchange brokercontracts.EvidenceExchange, model brokercontracts.SubmittedModel) *brokercontracts.ModelEvidenceResult {
	return &brokercontracts.ModelEvidenceResult{Scope: scope, Exchange: &exchange, SubmittedModel: &model}
}

func startUC03Owner(ctx context.Context, ports uc03OwnerPorts, exchange brokercontracts.EvidenceExchange) <-chan error {
	done := make(chan error, 1)
	go func() { done <- artifactgeneration.RunComponentStructureOwner(ctx, ports.port, exchange) }()
	return done
}

func receiveUC03Owner[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	select {
	case value, ok := <-channel:
		if !ok {
			t.Fatal("owner exchange channel closed")
		}
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for owner exchange")
		var zero T
		return zero
	}
}

func assertUC03ModelRequest(t *testing.T, got *brokercontracts.ModelEvidenceCall, bound brokercontracts.BoundModelSelection, exchange brokercontracts.EvidenceExchange) {
	t.Helper()
	if got == nil {
		t.Fatal("owner sent a nil model request")
	}
	if got.Scope != bound.Scope || got.ModelEntry != bound.ModelEntry {
		t.Fatalf("model request scope/entry = %#v/%q, want %#v/%q", got.Scope, got.ModelEntry, bound.Scope, bound.ModelEntry)
	}
	if got.Exchange == nil || *got.Exchange != exchange {
		t.Fatalf("model request exchange = %#v, want %#v", got.Exchange, exchange)
	}
	if got.Operation != brokercontracts.ModelEvidenceOperationInspectStructure || len(got.Draft) != 0 || got.Scenario != nil || got.FeatureSelection != nil {
		t.Fatalf("unexpected model request: %#v", got)
	}
}

func finishUC03Owner(t *testing.T, done <-chan error, staged <-chan *brokercontracts.StagedWorkflowResult) *brokercontracts.StagedWorkflowResult {
	t.Helper()
	if err := receiveUC03Owner(t, done); err != nil {
		t.Fatalf("owner returned error: %v", err)
	}
	result := receiveUC03Owner(t, staged)
	if result == nil {
		t.Fatal("owner staged a nil workflow result")
	}
	return result
}

func uc03Reply(t *testing.T, staged *brokercontracts.StagedWorkflowResult) sysengcontracts.ComponentStructureReply {
	t.Helper()
	if staged == nil {
		t.Fatal("missing staged result")
	}
	switch reply := staged.Reply.(type) {
	case sysengcontracts.ComponentStructureReply:
		return reply
	case *sysengcontracts.ComponentStructureReply:
		if reply != nil {
			return *reply
		}
	}
	t.Fatalf("staged reply has type %T, want ComponentStructureReply", staged.Reply)
	return sysengcontracts.ComponentStructureReply{}
}

func assertUC03Failure(t *testing.T, staged *brokercontracts.StagedWorkflowResult) sysengcontracts.ComponentStructureReply {
	t.Helper()
	reply := uc03Reply(t, staged)
	if reply.Structure != nil || reply.Failure == nil || reply.Failure.Reason == "" {
		t.Fatalf("reply = %#v, want typed generation failure", reply)
	}
	return reply
}

func TestUC03WorkflowDispatchOwnerReturnsStructureForBothUses(t *testing.T) {
	for _, intendedUse := range []agcontracts.StructureUse{agcontracts.StructureUseSetup, agcontracts.StructureUseComparison} {
		t.Run(string(intendedUse), func(t *testing.T) {
			ports := newUC03OwnerPorts()
			dispatch, bound, _ := uc03Dispatch("invocation-"+string(intendedUse), intendedUse)
			exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request-" + string(intendedUse)}
			ports.dispatch <- dispatch
			done := startUC03Owner(context.Background(), ports, exchange)

			assertUC03ModelRequest(t, receiveUC03Owner(t, ports.modelRequests), bound, exchange)
			ports.modelEvidence <- uc03Evidence(bound.Scope, exchange, uc03Model(uc03Category(true, "folder:service")))
			staged := finishUC03Owner(t, done, ports.staged)
			reply := uc03Reply(t, staged)
			if reply.Structure == nil || reply.Failure != nil {
				t.Fatalf("reply = %#v, want structure for %s", reply, intendedUse)
			}
			if reply.Structure.IntendedUse != intendedUse || !reflect.DeepEqual(reply.Structure.Folders, modelvalue.List[string]{"folder:service"}) {
				t.Fatalf("structure = %#v, want use %q and selected memberships", reply.Structure, intendedUse)
			}
			if len(staged.Effects) != 0 {
				t.Fatalf("read-only owner staged effects: %#v", staged.Effects)
			}
		})
	}
}

func TestUC03WorkflowDispatchOwnerAcceptsKnownEmptyCompleteCategory(t *testing.T) {
	ports := newUC03OwnerPorts()
	dispatch, bound, _ := uc03Dispatch("invocation-empty", agcontracts.StructureUseSetup)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request-empty"}
	ports.dispatch <- dispatch
	done := startUC03Owner(context.Background(), ports, exchange)
	assertUC03ModelRequest(t, receiveUC03Owner(t, ports.modelRequests), bound, exchange)
	ports.modelEvidence <- uc03Evidence(bound.Scope, exchange, uc03Model(uc03Category(true)))

	reply := uc03Reply(t, finishUC03Owner(t, done, ports.staged))
	if reply.Structure == nil || reply.Failure != nil || reply.Structure.Folders == nil || len(reply.Structure.Folders) != 0 {
		t.Fatalf("reply = %#v, want a structure with an established empty folders category", reply)
	}
}

func TestUC03WorkflowDispatchOwnerReportsIncompleteCategory(t *testing.T) {
	ports := newUC03OwnerPorts()
	dispatch, bound, _ := uc03Dispatch("invocation-incomplete", agcontracts.StructureUseSetup)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request-incomplete"}
	ports.dispatch <- dispatch
	done := startUC03Owner(context.Background(), ports, exchange)
	assertUC03ModelRequest(t, receiveUC03Owner(t, ports.modelRequests), bound, exchange)
	ports.modelEvidence <- uc03Evidence(bound.Scope, exchange, uc03Model(uc03Category(false)))

	reply := assertUC03Failure(t, finishUC03Owner(t, done, ports.staged))
	if !strings.Contains(strings.Join(reply.Failure.UnresolvedCategories, ","), "folders") {
		t.Fatalf("unresolved categories = %v, want folders", reply.Failure.UnresolvedCategories)
	}
}

func TestUC03WorkflowDispatchOwnerRoutesMissingOrUnreadableEvidenceThroughWorkflow(t *testing.T) {
	for _, test := range []struct {
		name     string
		evidence *brokercontracts.ModelEvidenceResult
	}{
		{name: "missing result"},
		{
			name: "unreadable result",
			evidence: func() *brokercontracts.ModelEvidenceResult {
				model := uc03Model(uc03Category(true, "folder:service"))
				model.Readable = false
				return uc03Evidence(brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "snapshot-42"}, brokercontracts.EvidenceExchange{InvocationId: "invocation-unreadable", RequestId: "request-unreadable"}, model)
			}(),
		},
		{
			name: "provider blocker",
			evidence: func() *brokercontracts.ModelEvidenceResult {
				blocker := "snapshot is unavailable"
				result := uc03Evidence(
					brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "snapshot-42"},
					brokercontracts.EvidenceExchange{InvocationId: "invocation-unreadable", RequestId: "request-unreadable"},
					uc03Model(uc03Category(true, "folder:service")),
				)
				result.Blocker = &blocker
				return result
			}(),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			ports := newUC03OwnerPorts()
			dispatch, bound, _ := uc03Dispatch("invocation-unreadable", agcontracts.StructureUseSetup)
			exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request-unreadable"}
			ports.dispatch <- dispatch
			done := startUC03Owner(context.Background(), ports, exchange)
			assertUC03ModelRequest(t, receiveUC03Owner(t, ports.modelRequests), bound, exchange)
			ports.modelEvidence <- test.evidence

			assertUC03Failure(t, finishUC03Owner(t, done, ports.staged))
		})
	}
}

func TestUC03WorkflowDispatchOwnerRejectsUntrustedProjectAndExchange(t *testing.T) {
	for _, test := range []struct {
		name    string
		prepare func(*brokercontracts.WorkflowDispatch, *brokercontracts.EvidenceExchange)
	}{
		{name: "project", prepare: func(dispatch *brokercontracts.WorkflowDispatch, _ *brokercontracts.EvidenceExchange) {
			dispatch.Caller.ProjectId = "project-other"
		}},
		{name: "exchange invocation", prepare: func(_ *brokercontracts.WorkflowDispatch, exchange *brokercontracts.EvidenceExchange) {
			exchange.InvocationId = "invocation-other"
		}},
		{name: "empty exchange request", prepare: func(_ *brokercontracts.WorkflowDispatch, exchange *brokercontracts.EvidenceExchange) {
			exchange.RequestId = ""
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ports := newUC03OwnerPorts()
			dispatch, _, _ := uc03Dispatch("invocation-current", agcontracts.StructureUseSetup)
			exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request-current"}
			test.prepare(&dispatch, &exchange)
			ports.dispatch <- dispatch
			if err := receiveUC03Owner(t, startUC03Owner(context.Background(), ports, exchange)); err == nil {
				t.Fatal("owner accepted untrusted project or exchange")
			}
			select {
			case request := <-ports.modelRequests:
				t.Fatalf("owner sent model request before rejecting dispatch: %#v", request)
			default:
			}
			select {
			case staged := <-ports.staged:
				t.Fatalf("owner staged a result for invalid dispatch: %#v", staged)
			default:
			}
		})
	}
}

func TestUC03WorkflowDispatchOwnerRetryUsesFreshExchangeAndEvidence(t *testing.T) {
	firstPorts := newUC03OwnerPorts()
	firstDispatch, firstBound, _ := uc03Dispatch("invocation-first", agcontracts.StructureUseSetup)
	firstExchange := brokercontracts.EvidenceExchange{InvocationId: firstDispatch.InvocationId, RequestId: "request-first"}
	firstPorts.dispatch <- firstDispatch
	firstDone := startUC03Owner(context.Background(), firstPorts, firstExchange)
	assertUC03ModelRequest(t, receiveUC03Owner(t, firstPorts.modelRequests), firstBound, firstExchange)
	firstPorts.modelEvidence <- uc03Evidence(firstBound.Scope, firstExchange, uc03Model(uc03Category(false)))
	assertUC03Failure(t, finishUC03Owner(t, firstDone, firstPorts.staged))

	secondPorts := newUC03OwnerPorts()
	secondDispatch, secondBound, _ := uc03Dispatch("invocation-second", agcontracts.StructureUseSetup)
	secondExchange := brokercontracts.EvidenceExchange{InvocationId: secondDispatch.InvocationId, RequestId: "request-second"}
	secondPorts.dispatch <- secondDispatch
	secondDone := startUC03Owner(context.Background(), secondPorts, secondExchange)
	assertUC03ModelRequest(t, receiveUC03Owner(t, secondPorts.modelRequests), secondBound, secondExchange)
	secondPorts.modelEvidence <- uc03Evidence(secondBound.Scope, secondExchange, uc03Model(uc03Category(true, "folder:new")))
	secondReply := uc03Reply(t, finishUC03Owner(t, secondDone, secondPorts.staged))
	if secondReply.Structure == nil || secondReply.Failure != nil || secondReply.Structure.Folders[0] != "folder:new" {
		t.Fatalf("retry reply = %#v, want fresh structure evidence", secondReply)
	}
	if firstExchange == secondExchange || firstDispatch.InvocationId == secondDispatch.InvocationId {
		t.Fatal("retry reused its invocation or evidence exchange")
	}
}

func TestUC03WorkflowDispatchOwnerRejectsStaleScopeAndExchange(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*brokercontracts.ModelEvidenceResult)
	}{
		{name: "stale snapshot", change: func(result *brokercontracts.ModelEvidenceResult) { result.Scope.SnapshotId = "snapshot-old" }},
		{name: "stale project", change: func(result *brokercontracts.ModelEvidenceResult) { result.Scope.ProjectId = "project-other" }},
		{name: "mismatched exchange", change: func(result *brokercontracts.ModelEvidenceResult) { result.Exchange.RequestId = "request-old" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			ports := newUC03OwnerPorts()
			dispatch, bound, _ := uc03Dispatch("invocation-current", agcontracts.StructureUseSetup)
			exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request-current"}
			ports.dispatch <- dispatch
			done := startUC03Owner(context.Background(), ports, exchange)
			assertUC03ModelRequest(t, receiveUC03Owner(t, ports.modelRequests), bound, exchange)
			stale := uc03Evidence(bound.Scope, exchange, uc03Model(uc03Category(true, "folder:stale")))
			test.change(stale)
			ports.modelEvidence <- stale
			if err := receiveUC03Owner(t, done); err == nil {
				t.Fatal("owner accepted stale model evidence")
			}
			select {
			case staged := <-ports.staged:
				t.Fatalf("owner released stale structure: %#v", staged)
			default:
			}
		})
	}
}

func TestUC03WorkflowDispatchOwnerPreservesCancellation(t *testing.T) {
	ports := newUC03OwnerPorts()
	dispatch, bound, _ := uc03Dispatch("invocation-cancel", agcontracts.StructureUseSetup)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request-cancel"}
	ports.dispatch <- dispatch
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startUC03Owner(ctx, ports, exchange)
	assertUC03ModelRequest(t, receiveUC03Owner(t, ports.modelRequests), bound, exchange)
	cancel()
	if err := receiveUC03Owner(t, done); err != context.Canceled {
		t.Fatalf("owner error = %v, want context cancellation", err)
	}
	select {
	case staged := <-ports.staged:
		t.Fatalf("owner staged a result after cancellation: %#v", staged)
	default:
	}
}

func TestUC03WorkflowDispatchOwnerLeavesPreCanceledDispatchQueued(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	dispatch, _, _ := uc03Dispatch("invocation", agcontracts.StructureUseSetup)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request"}
	for range 128 {
		ports := newUC03OwnerPorts()
		ports.dispatch <- dispatch
		err := artifactgeneration.RunComponentStructureOwner(ctx, ports.port, exchange)
		if err != context.Canceled || len(ports.dispatch) != 1 || len(ports.modelRequests) != 0 || len(ports.staged) != 0 {
			t.Fatalf("canceled dispatch was consumed or caused output: err=%v, queued=%d, requests=%d, staged=%d",
				err, len(ports.dispatch), len(ports.modelRequests), len(ports.staged))
		}
	}
}

func TestUC03WorkflowDispatchOwnerRetainsOriginalExchange(t *testing.T) {
	ports := newUC03OwnerPorts()
	dispatch, bound, _ := uc03Dispatch("invocation", agcontracts.StructureUseSetup)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request"}
	ports.dispatch <- dispatch
	done := startUC03Owner(t.Context(), ports, exchange)
	request := receiveUC03Owner(t, ports.modelRequests)
	assertUC03ModelRequest(t, request, bound, exchange)
	request.Exchange.RequestId = "another-request"
	model := uc03Model(uc03Category(true, "unexpected"))
	ports.modelEvidence <- &brokercontracts.ModelEvidenceResult{Scope: bound.Scope, Exchange: request.Exchange, SubmittedModel: &model}
	if err := receiveUC03Owner(t, done); err == nil || len(ports.staged) != 0 {
		t.Fatalf("changed exchange was accepted: err=%v, staged=%d", err, len(ports.staged))
	}
}

func TestUC03WorkflowDispatchOwnerHandlesClosedOutgoingPorts(t *testing.T) {
	for _, lane := range []string{"model request", "staged result"} {
		t.Run(lane, func(t *testing.T) {
			ports := newUC03OwnerPorts()
			dispatch, _, _ := uc03Dispatch("invocation", agcontracts.StructureUseComparison)
			exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "request"}
			if lane == "model request" {
				close(ports.modelRequests)
			} else {
				close(ports.staged)
				dispatch.ModelEvidenceSelection = nil
			}
			ports.dispatch <- dispatch
			defer func() {
				if panicValue := recover(); panicValue != nil {
					t.Errorf("closed %s lane panicked: %v", lane, panicValue)
				}
			}()
			if err := artifactgeneration.RunComponentStructureOwner(t.Context(), ports.port, exchange); err == nil {
				t.Errorf("closed %s lane returned success", lane)
			}
		})
	}
}

func TestUC03ShortSelection(t *testing.T) {
	for _, tc := range []struct {
		enabled         string
		duplicate, want bool
	}{
		{"", false, false}, {"1", false, true}, {"1", true, false},
	} {
		t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", tc.enabled)
		d, bound, _ := uc03Dispatch("alias", agcontracts.StructureUseSetup)
		q := d.Request.(sysengcontracts.GenerateComponentStructure)
		*q.Selection = "Pump"
		model := uc03Model(uc03Category(true, "src"))
		model.Components[0].SelectionKey = "A::Pump"
		if tc.duplicate {
			other := model.Components[0]
			other.SelectionKey = "B::Pump"
			model.Components = append(model.Components, other)
		}
		p := newUC03OwnerPorts()
		ex := brokercontracts.EvidenceExchange{InvocationId: d.InvocationId, RequestId: "inspect"}
		p.dispatch <- d
		p.modelEvidence <- uc03Evidence(bound.Scope, ex, model)
		got := uc03Reply(t, finishUC03Owner(t, startUC03Owner(t.Context(), p, ex), p.staged))
		if tc.duplicate && (got.Failure == nil || got.Failure.Reason != "multiple matching components" || got.Failure.UnresolvedSelection == nil || *got.Failure.UnresolvedSelection != "Pump") {
			t.Errorf("ambiguity reason: %+v", got.Failure)
		}
		if *q.Selection != "Pump" || model.Components[0].SelectionKey != "A::Pump" {
			t.Fatal("mutated request or evidence")
		}
		if (got.Structure != nil) != tc.want || (got.Failure != nil) == tc.want {
			t.Fatalf("short name %+v got %+v", tc, got)
		}
	}
}
