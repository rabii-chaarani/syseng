package verification_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC11OwnerUsesSubmittedScopeAndRunsTheGeneratedWorkflow(t *testing.T) {
	paths := modelvalue.List[string]{"src/a.go", "src/b.go", "src/empty.go"}
	stateA := &brokercontracts.ChangeEvidence{StateId: "state-a", Paths: modelvalue.List[brokercontracts.PathTestEvidence]{
		{Path: "src/a.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "update-only", Basis: "a update basis"}, {TestId: "both", Basis: "a shared update basis"}}, RunLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "both", Basis: "a shared run basis"}}},
		{Path: "src/b.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "update-b", Basis: "b update basis"}}, RunLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "run-only", Basis: "b run basis"}}},
		{Path: "src/empty.go"},
		{Path: "src/not-submitted.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "outside", Basis: "outside basis"}}},
	}}
	stateB := &brokercontracts.ChangeEvidence{StateId: "state-b", Paths: modelvalue.List[brokercontracts.PathTestEvidence]{
		{Path: "src/a.go", RunLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "run-b", Basis: "state b run basis"}}},
		{Path: "src/b.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "update-b2", Basis: "state b update basis"}}},
		{Path: "src/empty.go"},
	}}
	before, err := json.Marshal(stateA)
	if err != nil {
		t.Fatal(err)
	}
	calls, staged := runUC11OwnerCases(t,
		uc11OwnerCase{dispatch: uc11Dispatch("inv-a", "repo-a", paths), change: stateA},
		uc11OwnerCase{dispatch: uc11Dispatch("inv-b", "repo-b", paths), change: stateB},
		uc11OwnerCase{dispatch: uc11Dispatch("inv-subset", "repo-a", modelvalue.List[string]{"src/a.go"}), change: stateA},
	)
	for i, wantScope := range []brokercontracts.EvidenceScope{
		{ProjectId: "project-1", SnapshotId: "repo-a"},
		{ProjectId: "project-1", SnapshotId: "repo-b"},
		{ProjectId: "project-1", SnapshotId: "repo-a"},
	} {
		wantPaths := paths
		if i == 2 {
			wantPaths = modelvalue.List[string]{"src/a.go"}
		}
		if calls[i].Scope != wantScope || calls[i].UseCaseId != "UC11" || !reflect.DeepEqual(calls[i].Selection, wantPaths) {
			t.Fatalf("repository call %d = %+v", i, calls[i])
		}
		if calls[i].RelatedModel != nil {
			t.Fatalf("UC11 request unexpectedly carried model evidence: %+v", calls[i].RelatedModel)
		}
	}

	replyA := uc11Reply(t, staged[0])
	if !reflect.DeepEqual(replyA.TestsToUpdate, modelvalue.List[codecontracts.SelectedTest]{{TestId: "update-only", Bases: modelvalue.List[string]{"a update basis"}}, {TestId: "both", Bases: modelvalue.List[string]{"a shared update basis"}}, {TestId: "update-b", Bases: modelvalue.List[string]{"b update basis"}}}) {
		t.Fatalf("state A updates = %+v", replyA.TestsToUpdate)
	}
	if !reflect.DeepEqual(replyA.TestsToRun, modelvalue.List[codecontracts.SelectedTest]{{TestId: "both", Bases: modelvalue.List[string]{"a shared run basis"}}, {TestId: "run-only", Bases: modelvalue.List[string]{"b run basis"}}}) {
		t.Fatalf("state A runs = %+v", replyA.TestsToRun)
	}
	if !reflect.DeepEqual(replyA.EstablishedEmptyUpdates, modelvalue.List[string]{"src/empty.go"}) || !reflect.DeepEqual(replyA.EstablishedEmptyRuns, modelvalue.List[string]{"src/empty.go"}) || replyA.UpdatesIncomplete || replyA.RunsIncomplete {
		t.Fatalf("state A completeness = %+v", replyA)
	}

	replyB := uc11Reply(t, staged[1])
	if !reflect.DeepEqual(replyB.TestsToUpdate, modelvalue.List[codecontracts.SelectedTest]{{TestId: "update-b2", Bases: modelvalue.List[string]{"state b update basis"}}}) || !reflect.DeepEqual(replyB.TestsToRun, modelvalue.List[codecontracts.SelectedTest]{{TestId: "run-b", Bases: modelvalue.List[string]{"state b run basis"}}}) {
		t.Fatalf("state B selections = updates %+v, runs %+v", replyB.TestsToUpdate, replyB.TestsToRun)
	}
	if !reflect.DeepEqual(replyB.EstablishedEmptyUpdates, modelvalue.List[string]{"src/a.go", "src/empty.go"}) || !reflect.DeepEqual(replyB.EstablishedEmptyRuns, modelvalue.List[string]{"src/b.go", "src/empty.go"}) || replyB.UpdatesIncomplete || replyB.RunsIncomplete {
		t.Fatalf("state B completeness = %+v", replyB)
	}

	replySubset := uc11Reply(t, staged[2])
	if !reflect.DeepEqual(replySubset.TestsToUpdate, modelvalue.List[codecontracts.SelectedTest]{{TestId: "update-only", Bases: modelvalue.List[string]{"a update basis"}}, {TestId: "both", Bases: modelvalue.List[string]{"a shared update basis"}}}) || !reflect.DeepEqual(replySubset.TestsToRun, modelvalue.List[codecontracts.SelectedTest]{{TestId: "both", Bases: modelvalue.List[string]{"a shared run basis"}}}) {
		t.Fatalf("subset selections = updates %+v, runs %+v", replySubset.TestsToUpdate, replySubset.TestsToRun)
	}
	if len(replySubset.EstablishedEmptyUpdates) != 0 || len(replySubset.EstablishedEmptyRuns) != 0 {
		t.Fatalf("subset included evidence outside its paths: %+v", replySubset)
	}
	after, err := json.Marshal(stateA)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("provider ChangeEvidence was mutated: before %s, after %s", before, after)
	}
}

func TestUC11OwnerRetainsSelectionsAndReportsModeledGaps(t *testing.T) {
	cases := []uc11OwnerCase{
		{dispatch: uc11Dispatch("inv-unresolved", "repo-1", modelvalue.List[string]{"src/ok.go", "src/lost.go"}), change: &brokercontracts.ChangeEvidence{
			StateId: "repo-1", Paths: modelvalue.List[brokercontracts.PathTestEvidence]{{Path: "src/ok.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "update", Basis: "ok update"}}, RunLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "run", Basis: "ok run"}}}},
			PathFailures: modelvalue.List[brokercontracts.ResolutionGap]{{Path: "src/lost.go", Reason: "path timeout"}},
		}},
		{dispatch: uc11Dispatch("inv-update-gap", "repo-2", modelvalue.List[string]{"src/update-gap.go"}), change: &brokercontracts.ChangeEvidence{
			StateId: "repo-2", Paths: modelvalue.List[brokercontracts.PathTestEvidence]{{Path: "src/update-gap.go", RunLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "run", Basis: "run basis"}}, UpdateGaps: modelvalue.List[string]{"update map incomplete"}}},
		}},
		{dispatch: uc11Dispatch("inv-run-gap", "repo-3", modelvalue.List[string]{"src/run-gap.go"}), change: &brokercontracts.ChangeEvidence{
			StateId: "repo-3", Paths: modelvalue.List[brokercontracts.PathTestEvidence]{{Path: "src/run-gap.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "update", Basis: "update basis"}}, RunGaps: modelvalue.List[string]{"run map incomplete"}}},
		}},
	}
	_, staged := runUC11OwnerCases(t, cases...)

	unresolved := uc11Reply(t, staged[0])
	if !reflect.DeepEqual(unresolved.UnresolvedPaths, modelvalue.List[brokercontracts.ResolutionGap]{{Path: "src/lost.go", Reason: "path timeout"}}) || len(unresolved.TestsToUpdate) != 1 || len(unresolved.TestsToRun) != 1 || !unresolved.UpdatesIncomplete || !unresolved.RunsIncomplete {
		t.Fatalf("unresolved path result = %+v", unresolved)
	}
	updateGap := uc11Reply(t, staged[1])
	if len(updateGap.UpdateEvidenceGaps) != 1 || updateGap.UpdateEvidenceGaps[0].Path != "src/update-gap.go" || !reflect.DeepEqual(updateGap.UpdateEvidenceGaps[0].RunLinks, modelvalue.List[brokercontracts.TestLink]{{TestId: "run", Basis: "run basis"}}) || !reflect.DeepEqual(updateGap.UpdateEvidenceGaps[0].UpdateGaps, modelvalue.List[string]{"update map incomplete"}) || len(updateGap.TestsToUpdate) != 0 || len(updateGap.TestsToRun) != 1 || !updateGap.UpdatesIncomplete || updateGap.RunsIncomplete {
		t.Fatalf("update evidence gap result = %+v", updateGap)
	}
	runGap := uc11Reply(t, staged[2])
	if len(runGap.RunEvidenceGaps) != 1 || runGap.RunEvidenceGaps[0].Path != "src/run-gap.go" || !reflect.DeepEqual(runGap.RunEvidenceGaps[0].UpdateLinks, modelvalue.List[brokercontracts.TestLink]{{TestId: "update", Basis: "update basis"}}) || !reflect.DeepEqual(runGap.RunEvidenceGaps[0].RunGaps, modelvalue.List[string]{"run map incomplete"}) || len(runGap.TestsToUpdate) != 1 || len(runGap.TestsToRun) != 0 || runGap.UpdatesIncomplete || !runGap.RunsIncomplete {
		t.Fatalf("run evidence gap result = %+v", runGap)
	}
}

func TestUC11OwnerStartsFreshLifecycleForClarifiedRequest(t *testing.T) {
	unavailable := "state unavailable"
	_, staged := runUC11OwnerCases(t,
		uc11OwnerCase{dispatch: uc11Dispatch("inv-original", "repo-old", modelvalue.List[string]{"src/old.go"}), change: &brokercontracts.ChangeEvidence{StateId: "repo-old", UnavailableReason: &unavailable}},
		uc11OwnerCase{dispatch: uc11Dispatch("inv-clarified", "repo-new", modelvalue.List[string]{"src/new.go"}), change: &brokercontracts.ChangeEvidence{StateId: "repo-new", Paths: modelvalue.List[brokercontracts.PathTestEvidence]{{Path: "src/new.go", RunLinks: modelvalue.List[brokercontracts.TestLink]{{TestId: "new-test", Basis: "new path basis"}}}}}},
	)

	original := uc11Reply(t, staged[0])
	if !reflect.DeepEqual(original.UnresolvedPaths, modelvalue.List[brokercontracts.ResolutionGap]{{Path: "src/old.go", Reason: "state unavailable"}}) || !original.UpdatesIncomplete || !original.RunsIncomplete {
		t.Fatalf("original result = %+v", original)
	}
	clarified := uc11Reply(t, staged[1])
	if len(clarified.UnresolvedPaths) != 0 || len(clarified.UpdateEvidenceGaps) != 0 || len(clarified.RunEvidenceGaps) != 0 || len(clarified.TestsToUpdate) != 0 || !reflect.DeepEqual(clarified.TestsToRun, modelvalue.List[codecontracts.SelectedTest]{{TestId: "new-test", Bases: modelvalue.List[string]{"new path basis"}}}) || clarified.UpdatesIncomplete || clarified.RunsIncomplete {
		t.Fatalf("clarified result retained earlier evidence or missed current evidence: %+v", clarified)
	}
}

func TestUC11OwnerRejectsEvidenceOutsideAdmittedScope(t *testing.T) {
	dispatch := uc11Dispatch("inv-scope", "repo-1", modelvalue.List[string]{"src/a.go"})
	dispatch.RepositoryEvidenceScope.ProjectId = "other-project"
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	err := codeevidence.RunTestSelectionOwner(context.Background(), brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult),
	})
	if err == nil || len(requests) != 0 || len(staged) != 0 {
		t.Fatalf("out-of-scope dispatch returned err %v, provider requests %d, staged replies %d", err, len(requests), len(staged))
	}
}

func TestUC11OwnerRejectsProviderResultOutsideAdmittedScope(t *testing.T) {
	dispatch := uc11Dispatch("inv-result-scope", "repo-1", modelvalue.List[string]{"src/a.go"})
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	responses := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunTestSelectionOwner(context.Background(), brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses,
		})
	}()
	call := receiveUC11(t, requests)
	if call == nil {
		t.Fatal("owner sent a nil repository request")
	}
	call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-1"}
	exchange := *call.Exchange
	generation := "graph-1"
	responses <- &brokercontracts.RepositoryEvidenceResult{
		Scope:    brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "other-repo"},
		Exchange: &exchange, GraphGeneration: &generation, Change: &brokercontracts.ChangeEvidence{StateId: "other-repo"},
	}
	if err := receiveUC11(t, done); err == nil || len(staged) != 0 {
		t.Fatalf("mismatched repository reply returned err %v and staged %d replies", err, len(staged))
	}
}

func TestUC11OwnerAcceptsScopedEvidenceAndReportsProviderUnavailability(t *testing.T) {
	const path = "src/a.go"
	const unavailable = "repository evidence graph generation is unavailable"
	generation := "graph-1"
	change := &brokercontracts.ChangeEvidence{
		StateId: "repo-1", Paths: modelvalue.List[brokercontracts.PathTestEvidence]{{Path: path}},
	}
	for _, test := range []struct {
		name     string
		alias    bool
		exchange bool
		result   brokercontracts.RepositoryEvidenceResult
		wantGap  bool
	}{
		{name: "legacy optional exchange", result: brokercontracts.RepositoryEvidenceResult{GraphGeneration: &generation, Change: change}},
		{name: "resolved opaque key", alias: true, exchange: true, result: brokercontracts.RepositoryEvidenceResult{GraphGeneration: &generation, Change: change}},
		{name: "unavailable provider graph", exchange: true, result: brokercontracts.RepositoryEvidenceResult{Gaps: modelvalue.List[string]{unavailable}}, wantGap: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dispatch := uc11Dispatch("inv-approved", "repo-1", modelvalue.List[string]{path})
			if test.alias {
				request := dispatch.Request.(contracts.SelectTests)
				request.Repository.SnapshotKey = "opaque-key"
				dispatch.Request = request
			}
			dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
			dispatches <- dispatch
			close(dispatches)
			requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
			responses := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
			staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				done <- codeevidence.RunTestSelectionOwner(ctx, brokercontracts.WorkflowDispatchPort{
					Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses,
				})
			}()
			result := test.result
			select {
			case call := <-requests:
				if call.Scope.SnapshotId != "repo-1" {
					t.Fatalf("provider request used noncanonical scope: %+v", call.Scope)
				}
				result.Scope = call.Scope
				if test.exchange {
					call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-1"}
					exchange := *call.Exchange
					result.Exchange = &exchange
				}
			case err := <-done:
				t.Fatalf("owner exited before requesting scoped evidence: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			responses <- &result
			if err := receiveUC11(t, done); err != nil || len(staged) != 1 {
				t.Fatalf("owner did not stage one reply: err=%v, replies=%d", err, len(staged))
			}
			reply := uc11Reply(t, <-staged)
			if test.wantGap {
				want := modelvalue.List[brokercontracts.ResolutionGap]{{Path: path, Reason: unavailable}}
				if !reflect.DeepEqual(reply.UnresolvedPaths, want) || !reply.UpdatesIncomplete || !reply.RunsIncomplete || len(reply.TestsToUpdate) != 0 || len(reply.TestsToRun) != 0 {
					t.Fatalf("provider failure was not preserved as a modeled gap: %+v", reply)
				}
			} else if reply.UpdatesIncomplete || reply.RunsIncomplete || !reflect.DeepEqual(reply.EstablishedEmptyRuns, modelvalue.List[string]{path}) {
				t.Fatalf("established empty evidence was not retained: %+v", reply)
			}
		})
	}
}

func TestUC11OwnerPreCanceledContextLeavesReadyDispatchQueued(t *testing.T) {
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- uc11Dispatch("inv-canceled", "repo-1", modelvalue.List[string]{"src/a.go"})
	close(dispatches)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	err := codeevidence.RunTestSelectionOwner(ctx, brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult),
	})
	if !errors.Is(err, context.Canceled) || len(dispatches) != 1 || len(requests) != 0 || len(staged) != 0 {
		t.Fatalf("pre-canceled run = %v, queued dispatches %d, provider requests %d, staged replies %d", err, len(dispatches), len(requests), len(staged))
	}
}

func TestUC11OwnerCancellationInterruptsPortWaits(t *testing.T) {
	t.Run("repository request send", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		dispatches := make(chan brokercontracts.WorkflowDispatch)
		requests := make(chan *brokercontracts.RepositoryEvidenceCall)
		staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
		done := make(chan error, 1)
		go func() {
			done <- codeevidence.RunTestSelectionOwner(ctx, brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult)})
		}()
		dispatches <- uc11Dispatch("inv-send-wait", "repo-1", modelvalue.List[string]{"src/a.go"})
		close(dispatches)
		select {
		case err := <-done:
			t.Fatalf("owner returned before request cancellation: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
		cancel()
		if err := receiveUC11(t, done); !errors.Is(err, context.Canceled) || len(staged) != 0 {
			t.Fatalf("request send cancellation = %v, staged replies %d", err, len(staged))
		}
	})

	t.Run("repository response wait", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		dispatches := make(chan brokercontracts.WorkflowDispatch)
		requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
		staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
		done := make(chan error, 1)
		go func() {
			done <- codeevidence.RunTestSelectionOwner(ctx, brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult)})
		}()
		dispatches <- uc11Dispatch("inv-result-wait", "repo-1", modelvalue.List[string]{"src/a.go"})
		close(dispatches)
		call := receiveUC11(t, requests)
		if call == nil {
			t.Fatal("owner sent a nil repository request")
		}
		cancel()
		if err := receiveUC11(t, done); !errors.Is(err, context.Canceled) || len(staged) != 0 {
			t.Fatalf("repository response cancellation = %v, staged replies %d", err, len(staged))
		}
	})
}

func TestUC11OwnerReturnsErrorsForClosedPeerLanes(t *testing.T) {
	validDispatch := func() chan brokercontracts.WorkflowDispatch {
		dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
		dispatches <- uc11Dispatch("inv-closed", "repo-1", modelvalue.List[string]{"src/a.go"})
		close(dispatches)
		return dispatches
	}

	t.Run("closed request lane", func(t *testing.T) {
		requests := make(chan *brokercontracts.RepositoryEvidenceCall)
		close(requests)
		err := codeevidence.RunTestSelectionOwner(context.Background(), brokercontracts.WorkflowDispatchPort{Dispatch: validDispatch(), Staged: make(chan *brokercontracts.StagedWorkflowResult, 1), RepositoryRequest: requests, RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult)})
		if err == nil {
			t.Fatal("closed repository request lane did not return an error")
		}
	})

	t.Run("closed evidence lane", func(t *testing.T) {
		responses := make(chan *brokercontracts.RepositoryEvidenceResult)
		close(responses)
		err := codeevidence.RunTestSelectionOwner(context.Background(), brokercontracts.WorkflowDispatchPort{Dispatch: validDispatch(), Staged: make(chan *brokercontracts.StagedWorkflowResult, 1), RepositoryRequest: make(chan *brokercontracts.RepositoryEvidenceCall, 1), RepositoryEvidence: responses})
		if err == nil {
			t.Fatal("closed repository evidence lane did not return an error")
		}
	})

	t.Run("closed staged lane", func(t *testing.T) {
		dispatch := uc11Dispatch("inv-staged-closed", "repo-1", modelvalue.List[string]{"src/a.go"})
		dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
		dispatches <- dispatch
		close(dispatches)
		requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
		responses := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
		staged := make(chan *brokercontracts.StagedWorkflowResult)
		close(staged)
		done := make(chan error, 1)
		go func() {
			done <- codeevidence.RunTestSelectionOwner(context.Background(), brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses})
		}()
		call := receiveUC11(t, requests)
		if call == nil {
			t.Fatal("owner sent a nil repository request")
		}
		call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-1"}
		generation := "graph-1"
		exchange := *call.Exchange
		responses <- &brokercontracts.RepositoryEvidenceResult{Scope: call.Scope, Exchange: &exchange, GraphGeneration: &generation, Change: &brokercontracts.ChangeEvidence{StateId: "repo-1"}}
		if err := receiveUC11(t, done); err == nil {
			t.Fatal("closed staged lane did not return an error")
		}
	})
}

type uc11OwnerCase struct {
	dispatch brokercontracts.WorkflowDispatch
	change   *brokercontracts.ChangeEvidence
}

func uc11Dispatch(invocationID, snapshotID string, paths modelvalue.List[string]) brokercontracts.WorkflowDispatch {
	return brokercontracts.WorkflowDispatch{
		InvocationId: invocationID,
		Caller:       contracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-1", Role: contracts.CallerRoleAgent},
		Request: contracts.SelectTests{
			Repository:   contracts.SnapshotSelection{SnapshotKey: snapshotID},
			ChangedPaths: paths,
		},
		RepositoryEvidenceScope: &brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: snapshotID},
	}
}

func runUC11OwnerCases(t *testing.T, cases ...uc11OwnerCase) ([]*brokercontracts.RepositoryEvidenceCall, []*brokercontracts.StagedWorkflowResult) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dispatches := make(chan brokercontracts.WorkflowDispatch, len(cases))
	for _, testCase := range cases {
		dispatches <- testCase.dispatch
	}
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, len(cases))
	responses := make(chan *brokercontracts.RepositoryEvidenceResult, len(cases))
	staged := make(chan *brokercontracts.StagedWorkflowResult, len(cases))
	port := brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses}
	done := make(chan error, 1)
	go func() { done <- codeevidence.RunTestSelectionOwner(ctx, port) }()

	calls := make([]*brokercontracts.RepositoryEvidenceCall, 0, len(cases))
	results := make([]*brokercontracts.StagedWorkflowResult, 0, len(cases))
	for i, testCase := range cases {
		call := receiveUC11(t, requests)
		if call == nil || call.Exchange != nil {
			t.Fatalf("owner did not leave gateway exchange assignment to the gateway: %+v", call)
		}
		calls = append(calls, call)
		call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: testCase.dispatch.InvocationId, RequestId: fmt.Sprintf("repository-%d", i)}
		generation := fmt.Sprintf("graph-%d", i)
		exchange := *call.Exchange
		responses <- &brokercontracts.RepositoryEvidenceResult{Scope: call.Scope, Exchange: &exchange, GraphGeneration: &generation, Change: testCase.change}
		results = append(results, receiveUC11(t, staged))
	}
	if err := receiveUC11(t, done); err != nil {
		t.Fatalf("UC11 owner returned an error: %v", err)
	}
	return calls, results
}

func receiveUC11[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-time.After(3 * time.Second):
		var zero T
		t.Fatal("timed out waiting for UC11 owner")
		return zero
	}
}

func uc11Reply(t *testing.T, staged *brokercontracts.StagedWorkflowResult) contracts.TestSelectionReply {
	t.Helper()
	if staged == nil {
		t.Fatal("UC11 owner did not stage a result")
	}
	reply, ok := staged.Reply.(contracts.TestSelectionReply)
	if !ok {
		t.Fatalf("staged reply has type %T, want typed TestSelectionReply", staged.Reply)
	}
	if len(staged.Effects) != 0 {
		t.Fatalf("test selection staged effects: %+v", staged.Effects)
	}
	return reply
}
