package projectRecords

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDraftGateway(t *testing.T) {
	for _, which := range []string{"disabled", "deny", "allow"} {
		t.Run(which, func(t *testing.T) {
			_, a, w, obs := draftFixture(t)
			a.ProfileId = "claude-code"
			a.ActualRoute = a.Operation
			observed := make(chan api.AgentAttempt, 1)
			observed <- a
			reports := make(chan api.AttemptReport, 1)
			host := api.HostObservationPort{Observed: observed, Report: reports}
			results := make(chan *bc.ProjectRecordsResult, 1)
			results <- &bc.ProjectRecordsResult{Policy: &bc.StoredAttemptPolicy{ProjectId: "proj", AttemptId: a.AttemptId, Operation: a.Operation, PolicyRevision: "p1", Workflow: "NativeDesign", Step: "Design", RequiredTool: a.Operation, RequiredStep: "Design", StepPermits: true}}
			g := gateway.OperationGateway{Records: bc.ProjectRecordsPortPeer{Selection: make(chan *bc.RecordSelection, 1), Records: results}, BindAgentCall: func(api.AgentCall) (string, string, error) { return a.Operation, *a.RequestFingerprint, nil }, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
			if which == "deny" {
				obs.Work.ModelingPatterns = []string{"danger"}
			}
			op := gateway.DraftOperation{Enabled: which != "disabled", Apply: w.Edit(obs)}
			src, err := g.HandleDraft(t.Context(), host, api.AgentDispatch{Attempt: a, Request: api.DesignCall{}}, op)
			if which == "disabled" {
				if err == nil || src != nil || len(observed) != 1 {
					t.Fatal("disabled admission")
				}
				return
			}
			if len(reports) != 1 {
				t.Fatalf("missing report: %v", err)
			}
			r := <-reports
			if which == "deny" {
				if err == nil || src != nil || len(r.EffectOutcomes) != 1 || r.EffectOutcomes[0] != "independent denial" {
					t.Fatalf("denial: %+v %v", r, err)
				}
			} else if err != nil || src == nil || len(r.EffectOutcomes) != 1 || r.EffectOutcomes[0] != "effect produced" {
				t.Fatalf("commit: %+v %v", r, err)
			}
		})
	}
}
