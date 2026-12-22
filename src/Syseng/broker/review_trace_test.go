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

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	model "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestMilestone5ProtectedTrace(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "model/demo.sysml"), []byte("package Demo { action def Work; }"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "model/other.sysml"), []byte("package Other { action def Work; action def Missing; }"), 0600); err != nil {
		t.Fatal(err)
	}
	cli, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	adapter := model.Adapter{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "m"}, SnapshotRoot: root, SysML: cli}
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "p", Role: api.CallerRoleEngineer}
	for _, mode := range []string{"reverse outage", "observer down", "action", "function", "missing", "graph unavailable", "ambiguous", "outside", "no proof", "contradiction", "wrong proof"} {
		t.Run(mode, func(t *testing.T) {
			ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
			defer stop()
			request := api.TraceCorrespondences{Model: api.ModelSelection{SnapshotKey: "m", ModelEntry: "model/demo.sysml"}, Repository: api.SnapshotSelection{SnapshotKey: "alias"}, Selection: "Work", EndpointKind: bc.EndpointKindActionEndpoint}
			if mode == "reverse outage" || mode == "function" || mode == "ambiguous" || mode == "outside" || mode == "no proof" || mode == "contradiction" || mode == "wrong proof" {
				request.Selection = "run"
				request.EndpointKind = bc.EndpointKindFunctionEndpoint
			}
			payload, _ := json.Marshal(request)
			verified, retire := engineeradmission.WithVerifiedIngress(ctx, caller, payload)
			defer retire()
			raw, err := broker.NewTraceHandler(adapter.Run, traceRepository(mode))(verified, caller, payload)
			if mode == "contradiction" || mode == "wrong proof" {
				if err == nil {
					t.Fatal("accepted inconsistent evidence", string(raw))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var r api.CorrespondenceReply
			if err = json.Unmarshal(raw, &r); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "action":
				if !slices.Equal(r.Counterparts, []string{"app.run", "app.log"}) {
					t.Fatal(r)
				}
			case "function":
				if !slices.Equal(r.Counterparts, []string{"Demo::Work"}) {
					t.Fatal(r)
				}
			case "outside":
				if r.OutsideScopeFor == nil || len(r.Counterparts) > 0 {
					t.Fatal(r)
				}
			case "no proof":
				if r.TraceGapFor == nil || r.OutsideScopeFor != nil {
					t.Fatal(r)
				}
			case "ambiguous":
				if r.ClarificationFor == nil || len(r.Counterparts) > 0 {
					t.Fatal(r)
				}
			default:
				if r.TraceGapFor == nil || len(r.Counterparts) > 0 {
					t.Fatal(r)
				}
			}
		})
	}
}
func traceRepository(mode string) func(context.Context, bc.RepositoryEvidencePort) error {
	return func(ctx context.Context, port bc.RepositoryEvidencePort) error {
		resolve := func(context.Context, bc.RepositorySelectionResolutionCall) (bc.EvidenceScope, error) {
			return bc.EvidenceScope{ProjectId: "p", SnapshotId: "code"}, nil
		}
		graph := func(_ context.Context, s bc.EvidenceScope) (bc.EvidenceScope, string, error) {
			if mode == "graph unavailable" {
				return s, "", nil
			}
			return s, "g", nil
		}
		observe := func(_ context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			r := bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("g")}
			if c.TraceSelection != nil {
				ids := []string{"app.run"}
				if mode == "ambiguous" {
					ids = append(ids, "other.run")
				}
				r.TraceSelection = &bc.TraceEndpointLookupResult{PinnedSelection: *c.TraceSelection, EstablishedEndpointIds: ids, Complete: true}
				if mode == "outside" || mode == "contradiction" || mode == "wrong proof" {
					r.TraceSelection.OutsideScope = &bc.TraceOutsideScopeProof{EndpointId: "app.run", ScopeEvidenceId: "proof"}
					if mode == "wrong proof" {
						r.TraceSelection.OutsideScope.EndpointId = "different"
					}
				}
			} else {
				if mode == "reverse outage" || mode == "observer down" {
					return bc.RepositoryEvidenceResult{}, context.DeadlineExceeded
				}
				links := []bc.TraceLinkCandidate{{FunctionId: "app.run", ActionId: "Demo::Work"}}
				if mode == "action" {
					links = append(links, bc.TraceLinkCandidate{FunctionId: "app.log", ActionId: "Demo::Work"})
				}
				if mode == "function" {
					links = append(links, bc.TraceLinkCandidate{FunctionId: "app.run", ActionId: "Other::Missing"})
				}
				if mode == "missing" || mode == "outside" || mode == "no proof" {
					links = nil
				}
				r.TraceLinks = &bc.TraceRepositoryLinkResult{ForEndpoint: *c.TraceLinks, Links: links}
			}
			return r, nil
		}
		repo.RunWithTraceResolver(ctx, port, observe, resolve, graph)
		return ctx.Err()
	}
}
