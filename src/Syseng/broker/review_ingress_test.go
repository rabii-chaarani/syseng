package broker_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	model "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestMilestone5ProtectedReview(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "model/demo.sysml"), []byte("package Demo { part def Pump; }"), 0600); err != nil {
		t.Fatal(err)
	}
	cli, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	adapter := model.Adapter{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "m"}, SnapshotRoot: root, SysML: cli}
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "p", Role: api.CallerRoleEngineer}
	payload, _ := json.Marshal(api.ReviewDesign{Model: api.ModelSelection{ModelEntry: "model/demo.sysml", SnapshotKey: "m"}})
	handler := broker.NewDesignReviewHandler(adapter.Run)
	ctx, retire := engineeradmission.WithVerifiedIngress(t.Context(), caller, payload)
	defer retire()
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "")
	if _, err := handler(ctx, caller, payload); err == nil {
		t.Fatal("disabled")
	}
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	if _, err := handler(t.Context(), caller, payload); err == nil {
		t.Fatal("unverified")
	}
	raw, err := handler(ctx, caller, payload)
	if err != nil {
		t.Fatal(err)
	}
	var reply api.DesignReviewReply
	if err = json.Unmarshal(raw, &reply); err != nil || reply.Material == nil || !slices.Equal(reply.Material.Architecture, []string{"Demo::Pump"}) {
		t.Fatalf("%s %v", raw, err)
	}
	if _, err := handler(ctx, caller, payload); err == nil {
		t.Fatal("replay")
	}
}
func TestMilestone5TraceRejectsSubstitution(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "p", Role: api.CallerRoleEngineer}
	payload, _ := json.Marshal(api.TraceCorrespondences{Model: api.ModelSelection{SnapshotKey: "alias", ModelEntry: "entry"}, Repository: api.SnapshotSelection{SnapshotKey: "repo"}, Selection: "work", EndpointKind: bc.EndpointKindActionEndpoint})
	verified, retire := engineeradmission.WithVerifiedIngress(t.Context(), caller, payload)
	defer retire()
	modelRun := func(ctx context.Context, p bc.ModelEvidencePort) error {
		c := <-p.ResolveSelection
		if c.SnapshotKey != "alias" || c.Caller != caller || c.ModelEntry != "entry" {
			return context.Canceled
		}
		p.ResolvedSelection <- &bc.ModelSelectionResolutionResult{Exchange: c.Exchange, Bound: &bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "verified"}, ModelEntry: "model/entry.sysml"}}
		return nil
	}
	seen := make(chan bool, 1)
	repo := func(ctx context.Context, p bc.RepositoryEvidencePort) error {
		c := <-p.ResolveSelection
		seen <- c.BindTraceGraph != nil && *c.BindTraceGraph && c.SnapshotKey == "repo"
		ex := c.Exchange
		ex.RequestId = "stale"
		p.ResolvedSelection <- &bc.RepositorySelectionResolutionResult{Exchange: ex, Scope: &bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}, TraceGraph: &bc.TraceRepositoryGraphSelection{Generation: new("g")}}
		return nil
	}
	if _, err := broker.NewTraceHandler(modelRun, repo)(verified, caller, payload); err == nil || len(seen) != 1 || !<-seen {
		t.Fatal("incorrect resolution", err)
	}
}

func TestMilestone5UnreadableReview(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	for _, name := range []string{"missing", "invalid", "root"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
				t.Fatal(err)
			}
			if name == "invalid" {
				if err := os.WriteFile(filepath.Join(root, "model/demo.sysml"), []byte("package Demo { part p : Unresolved; }"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			adapter := model.Adapter{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "m"}, SnapshotRoot: root, SysML: "sysml"}
			caller := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "p", Role: api.CallerRoleEngineer}
			entry := "model/demo.sysml"
			if name == "root" {
				entry = "demo.sysml"
			}
			payload, _ := json.Marshal(api.ReviewDesign{Model: api.ModelSelection{ModelEntry: entry, SnapshotKey: "m"}})
			ctx, retire := engineeradmission.WithVerifiedIngress(t.Context(), caller, payload)
			defer retire()
			raw, err := broker.NewDesignReviewHandler(adapter.Run)(ctx, caller, payload)
			if err != nil {
				t.Fatal(err)
			}
			var reply api.DesignReviewReply
			if json.Unmarshal(raw, &reply) != nil || reply.Material != nil || reply.Blocker == nil || *reply.Blocker == "" {
				t.Fatalf("missing read reason %s", raw)
			}
		})
	}
}

func TestMilestone5SelectionExchangeMutation(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "p", Role: api.CallerRoleEngineer}
	payload, _ := json.Marshal(api.ReviewDesign{Model: api.ModelSelection{ModelEntry: "model/demo.sysml", SnapshotKey: "m"}})
	ctx, retire := engineeradmission.WithVerifiedIngress(t.Context(), caller, payload)
	defer retire()
	handler := broker.NewDesignReviewHandler(func(ctx context.Context, port bc.ModelEvidencePort) error {
		c := <-port.ResolveSelection
		c.Exchange.RequestId = "substituted"
		port.ResolvedSelection <- &bc.ModelSelectionResolutionResult{Exchange: c.Exchange, ReadFailure: &bc.ModelSelectionReadFailure{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "m"}, Reason: "missing"}}
		return nil
	})
	if _, err := handler(ctx, caller, payload); err == nil {
		t.Fatal("accepted substituted exchange")
	}
}
