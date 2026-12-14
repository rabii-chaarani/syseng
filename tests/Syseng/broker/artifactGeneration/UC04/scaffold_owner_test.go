package verification_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	ag "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	port "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func scaffoldDispatch(id string) port.WorkflowDispatch {
	return port.WorkflowDispatch{
		InvocationId: id, Caller: api.AuthenticatedCaller{PrincipalId: "agent-a", Role: "agent", ProjectId: "p"},
		Request:                api.GenerateScaffold{Model: api.ModelSelection{SnapshotKey: "working", ModelEntry: "entry"}},
		ModelEvidenceSelection: &port.BoundModelSelection{Scope: port.EvidenceScope{ProjectId: "p", SnapshotId: "rev-" + id}, ModelEntry: "model/entry.sysml"},
	}
}

func scaffoldFacts(id string, input facts.ScaffoldSubmission) ag.ScaffoldEvidence {
	return ag.ScaffoldEvidence{InvocationID: id,
		Caller:     api.AuthenticatedCaller{PrincipalId: "agent-a", Role: "agent", ProjectId: "p"},
		Requested:  api.ModelSelection{SnapshotKey: "working", ModelEntry: "entry"},
		Selection:  port.BoundModelSelection{Scope: port.EvidenceScope{ProjectId: "p", SnapshotId: "rev-" + id}, ModelEntry: "model/entry.sysml"},
		Submission: input}
}

type scaffoldRun struct {
	lifecycle *ag.RepositoryScaffoldInvocation
	stage     *port.StagedWorkflowResult
}

func runScaffold(t *testing.T, dispatch port.WorkflowDispatch, evidence ag.ScaffoldEvidence) (scaffoldRun, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var run scaffoldRun
	gateway := func(ctx context.Context, p port.WorkflowDispatchPortPeer) error {
		select {
		case p.Dispatch <- dispatch:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case run.stage = <-p.Staged:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	owner := func(ctx context.Context, p port.WorkflowDispatchPort) error {
		var err error
		run.lifecycle, err = ag.RunScaffoldOwner(ctx, p, evidence)
		return err
	}
	err := broker.WithGenerationOperations(ctx, gateway, owner)
	if ctx.Err() != nil {
		t.Fatal("exchange deadline", err)
	}
	return run, err
}

func scaffoldReply(t *testing.T, id string, input facts.ScaffoldSubmission) (api.ScaffoldReply, *ag.RepositoryScaffoldInvocation) {
	t.Helper()
	dispatch := scaffoldDispatch(id)
	if id == "retry" {
		request := dispatch.Request.(api.GenerateScaffold)
		dispatch.Request = &request
	}
	run, err := runScaffold(t, dispatch, scaffoldFacts(id, input))
	if err != nil || run.stage == nil || len(run.stage.Effects) != 0 || run.lifecycle == nil {
		t.Fatalf("stage=%#v err=%v", run.stage, err)
	}
	reply, ok := run.stage.Reply.(api.ScaffoldReply)
	if !ok {
		t.Fatalf("unexpected reply %T", run.stage.Reply)
	}
	return reply, run.lifecycle
}

func ownership(name string) facts.ScaffoldSubmission {
	return facts.ScaffoldSubmission{Components: []facts.ModelledComponent{
		{ComponentName: name}, {ComponentName: "Worker", OwningComponents: []string{name}},
	}}
}

func expectScaffold(t *testing.T, id string, input facts.ScaffoldSubmission, want [][]string) *ag.RepositoryScaffoldInvocation {
	t.Helper()
	reply, life := scaffoldReply(t, id, input)
	if life.Snapshot().State != "scaffoldReturned" || reply.Blocker != nil || reply.Scaffold == nil {
		t.Fatalf("%s: %#v", life.Snapshot().State, reply)
	}
	paths := [][]string{}
	for _, dir := range reply.Scaffold.Directories {
		paths = append(paths, []string(dir.Segments))
	}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("got %v want %v", paths, want)
	}
	return life
}

func TestScaffoldOwnerVCUC0401(t *testing.T) {
	expectScaffold(t, "original", ownership("Core"), [][]string{{"Core"}, {"Core", "Worker"}})
	expectScaffold(t, "moved", ownership("Service"), [][]string{{"Service"}, {"Service", "Worker"}})
	expectScaffold(t, "empty", facts.ScaffoldSubmission{}, [][]string{})
}

func TestScaffoldOwnerVCUC0402(t *testing.T) {
	read, layout := "model cannot be read", "owner of Worker is unresolved"
	for _, tc := range []struct {
		name  string
		input facts.ScaffoldSubmission
		want  string
	}{
		{"unreadable", facts.ScaffoldSubmission{ReadDiagnostic: &read}, read},
		{"layout", facts.ScaffoldSubmission{LayoutDiagnostic: &layout}, layout},
		{"both", facts.ScaffoldSubmission{ReadDiagnostic: &read, LayoutDiagnostic: &layout}, read},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply, prior := scaffoldReply(t, tc.name, tc.input)
			if prior.Snapshot().State != "generationBlocked" || reply.Scaffold != nil || reply.Blocker == nil || *reply.Blocker != tc.want {
				t.Fatalf("wrong blocked result %#v", reply)
			}
			retry := expectScaffold(t, "retry", ownership("Service"), [][]string{{"Service"}, {"Service", "Worker"}})
			retained, err := modelvalue.ToGo[*string](prior.Snapshot().Slots["blocker"], nil)
			if prior == retry || prior.Snapshot().State != "generationBlocked" || err != nil || retained == nil || *retained != tc.want {
				t.Fatal("retry changed prior invocation", err)
			}
		})
	}
}

func TestScaffoldOwnerRejectsMixedEvidence(t *testing.T) {
	for name, change := range map[string]func(*port.WorkflowDispatch){
		"invocation": func(d *port.WorkflowDispatch) { d.InvocationId = "other" },
		"snapshot":   func(d *port.WorkflowDispatch) { d.ModelEvidenceSelection.Scope.SnapshotId = "foreign" },
		"project": func(d *port.WorkflowDispatch) {
			d.Caller.ProjectId = "q"
			d.ModelEvidenceSelection.Scope.ProjectId = "q"
		},
		"principal": func(d *port.WorkflowDispatch) { d.Caller.PrincipalId = "agent-b" },
		"entry":     func(d *port.WorkflowDispatch) { d.ModelEvidenceSelection.ModelEntry = "another.sysml" },
		"missing":   func(d *port.WorkflowDispatch) { d.ModelEvidenceSelection = nil },
		"request": func(d *port.WorkflowDispatch) {
			d.Request = api.GenerateScaffold{Model: api.ModelSelection{ModelEntry: "other", SnapshotKey: "working"}}
		},
		"operation": func(d *port.WorkflowDispatch) { d.Request = api.GenerateSource{} },
		"typed nil": func(d *port.WorkflowDispatch) { d.Request = (*api.GenerateScaffold)(nil) },
		"unrelated": func(d *port.WorkflowDispatch) { d.RepositoryEvidenceScope = &port.EvidenceScope{} },
	} {
		t.Run(name, func(t *testing.T) {
			d := scaffoldDispatch("one")
			change(&d)
			run, err := runScaffold(t, d, scaffoldFacts("one", ownership("Core")))
			if err == nil || run.stage != nil || run.lifecycle != nil {
				t.Fatalf("mixed evidence accepted: %+v %v", run, err)
			}
		})
	}
}

func TestScaffoldOwnerTeardown(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	evidence := scaffoldFacts("one", ownership("Core"))
	requests := make(chan port.WorkflowDispatch, 1)
	staged := make(chan *port.StagedWorkflowResult, 1)
	p := port.WorkflowDispatchPort{Dispatch: requests, Staged: staged}
	requests <- scaffoldDispatch("one")
	stopped, stop := context.WithCancel(ctx)
	stop()
	if _, err := ag.RunScaffoldOwner(stopped, p, evidence); !errors.Is(err, context.Canceled) || len(requests) != 1 || len(staged) != 0 {
		t.Fatal("canceled dispatch", err)
	}
	close(staged)
	if _, err := ag.RunScaffoldOwner(ctx, p, evidence); err == nil {
		t.Fatal("closed stage accepted")
	}
	close(requests)
	if _, err := ag.RunScaffoldOwner(ctx, p, evidence); err == nil || ctx.Err() != nil {
		t.Fatal("closed dispatch", err)
	}
	if _, err := ag.RunScaffoldOwner(ctx, port.WorkflowDispatchPort{}, evidence); err == nil || ctx.Err() != nil {
		t.Fatal("missing port", err)
	}
}
