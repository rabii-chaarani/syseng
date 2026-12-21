package verification_test

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	review "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"slices"
	"testing"
)

func TestMilestone5ReviewOwner(t *testing.T) {
	for _, mode := range []string{"complete", "partial", "unreadable", "wrong entry", "wrong scope", "wrong exchange", "wrong variant", "wrong read failure"} {
		t.Run(mode, func(t *testing.T) {
			scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "snap"}
			bound := bc.BoundModelSelection{Scope: scope, ModelEntry: "design.sysml"}
			d := bc.WorkflowDispatch{InvocationId: "id", Caller: api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "me", ProjectId: "p"}, Request: api.ReviewDesign{Model: api.ModelSelection{SnapshotKey: "snap", ModelEntry: bound.ModelEntry}}, ModelEvidenceSelection: &bound}
			if mode == "unreadable" {
				d.ModelEvidenceSelection = nil
				d.DesignReviewReadFailure = &bc.ModelSelectionReadFailure{Scope: scope, Reason: "denied"}
			}
			input := make(chan bc.WorkflowDispatch, 1)
			input <- d
			close(input)
			staged := make(chan *bc.StagedWorkflowResult, 1)
			requests := make(chan *bc.ModelEvidenceCall, 1)
			results := make(chan *bc.ModelEvidenceResult, 1)
			done := make(chan error, 1)
			go func() {
				done <- review.RunReviewOwner(t.Context(), bc.WorkflowDispatchPort{Dispatch: input, Staged: staged, ModelRequest: requests, ModelEvidence: results})
			}()
			if mode != "unreadable" {
				select {
				case err := <-done:
					t.Fatal("early exit", err)
				case c := <-requests:
					if c.Scope != scope || c.Exchange == nil || c.Exchange.InvocationId != "id" || c.Operation != bc.ModelEvidenceOperationInspectDesignReview || c.ModelEntry != bound.ModelEntry {
						t.Fatal(c)
					}
					ex := *c.Exchange
					facts := bc.SelectedModelEvidence{Resolved: bc.ReviewMaterial{Architecture: []string{"A"}}, ExpectedDesign: []string{"A"}}
					if mode == "partial" {
						facts.ExpectedDesign = append(facts.ExpectedDesign, "I")
						facts.ExpectedLinks = []string{"A -> R"}
					}
					r := &bc.ModelEvidenceResult{Scope: scope, Exchange: &ex, DesignReview: &bc.DesignReviewEvidenceReceipt{ModelEntry: c.ModelEntry, Selected: facts}}
					switch mode {
					case "wrong entry":
						r.DesignReview.ModelEntry = "other"
					case "wrong scope":
						r.Scope.SnapshotId = "other"
					case "wrong variant":
						r.Diagnostics = &bc.ModelDiagnostics{}
					case "wrong read failure":
						r.DesignReview.Selected.ReadBlocker = new("failed")
					case "wrong exchange":
						ex.RequestId = "other"
					}
					results <- r
				}
			}
			err := <-done
			if mode[:5] == "wrong" {
				if err == nil || len(staged) != 0 {
					t.Fatal("accepted mismatched review")
				}
				return
			}
			if err != nil || len(staged) != 1 {
				t.Fatal("missing review", err)
			}
			reply := (<-staged).Reply.(api.DesignReviewReply)
			if mode == "unreadable" {
				if reply.Blocker == nil || *reply.Blocker != "denied" || reply.Material != nil || len(requests) != 0 {
					t.Fatal(reply)
				}
				return
			}
			if reply.Material == nil || !slices.Equal(reply.Material.Architecture, []string{"A"}) || reply.Blocker != nil {
				t.Fatal(reply)
			}
			if mode == "partial" && (!slices.Equal(reply.MissingDesign, []string{"I"}) || !slices.Equal(reply.MissingLinks, []string{"A -> R"})) {
				t.Fatal(reply)
			}
		})
	}
}
