package broker_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	model "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestGovernedInvestigationProviders(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_FEATURE_LOOKUP", "1")
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	cli, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "model/entry.sysml"), []byte("package Demo { action def Run; }"), 0600); err != nil {
		t.Fatal(err)
	}
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "p", Role: api.CallerRoleEngineer}
	adapter := model.Adapter{SysML: cli, SnapshotRoot: root, Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "model-1"}}
	for _, mode := range []string{"matching", "wrong revision", "unavailable", "wrong model"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			request := api.InvestigateFeature{Model: api.ModelSelection{SnapshotKey: "model-1", ModelEntry: "model/entry.sysml"}, Repository: &api.SnapshotSelection{SnapshotKey: "code-1"}, Selection: new("Demo::Run")}
			if mode == "wrong model" {
				request.Model.SnapshotKey = "model-2"
			}
			payload, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			verified, retire := engineeradmission.WithVerifiedIngress(ctx, caller, payload)
			defer retire()
			bound, release, err := engineeradmission.BindInvestigation(verified, caller, payload)
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			resolve := func(_ context.Context, c bc.RepositorySelectionResolutionCall) (bc.EvidenceScope, error) {
				return bc.EvidenceScope{ProjectId: "p", SnapshotId: "code-1"}, nil
			}
			observe := func(_ context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
				if c.Exchange == nil || c.Exchange.InvocationId == "" || c.Exchange.RequestId == "" || c.Scope.SnapshotId != "code-1" || c.RelatedModel == nil || c.RelatedModel.Scope != adapter.Scope || !slices.Equal(c.Selection, []string{"Demo::Run"}) {
					t.Errorf("bad repository request %+v", c)
				}
				result := bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, MatchedModel: c.RelatedModel, MatchedFeatureKey: new("Demo::Run"), GraphGeneration: new("fixture-1"), Links: []bc.RealisationEvidence{{ActionId: "Demo::Run", FunctionId: "demo.Run", EstablishedInScope: true}}}
				if mode == "wrong revision" {
					result.Scope.SnapshotId = "code-2"
				}
				return result, nil
			}
			if mode == "unavailable" {
				observe = nil
			}
			run := func(ctx context.Context, p bc.RepositoryEvidencePort) error {
				repo.RunWithSelectionResolver(ctx, p, observe, resolve)
				return ctx.Err()
			}
			gatewayAdmission := gateway.NewEngineerUC06AdmissionWithProviders(bc.WorkflowDispatchPortPeer{}, adapter.Run, run)
			reply, err := gatewayAdmission.AdmitEngineerInvestigation(bound, payload)
			if mode == "wrong model" {
				if err == nil || reply.Context != nil {
					t.Fatalf("wrong model accepted %+v", reply)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if reply.Context == nil || !slices.Contains(reply.Context.Actions, "Demo::Run") {
				t.Fatalf("lost model facts %+v", reply)
			}
			if mode == "matching" {
				if !slices.Equal(reply.Context.Functions, []string{"demo.Run"}) {
					t.Fatalf("missing link %+v", reply.Context)
				}
			} else if len(reply.Context.Functions) != 0 || !slices.Contains(reply.Context.Gaps, "missing function") {
				t.Fatalf("unverified link %+v", reply.Context)
			}
		})
	}
}

func TestDetachedInvestigationExpiresWithIngress(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "e", ProjectId: "p", Role: api.CallerRoleEngineer}
	payload, err := json.Marshal(api.InvestigateFeature{Model: api.ModelSelection{SnapshotKey: "s", ModelEntry: "model/main.sysml"}})
	if err != nil {
		t.Fatal(err)
	}
	verified, retire := engineeradmission.WithVerifiedIngress(t.Context(), caller, payload)
	detached, cancel := context.WithCancel(context.WithoutCancel(verified))
	defer cancel()
	bound, release, err := engineeradmission.BindInvestigation(detached, caller, payload)
	retire()
	if err != nil {
		return
	}
	defer release()
	if _, _, err := engineeradmission.ConsumeInvestigation(bound, payload); err == nil {
		t.Fatal("retired investigation accepted")
	}
}
