package designcontrol_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestRegisteredDraft(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	const entry = "model/system_model.sysml"
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, entry), []byte("package Base;"), 0600); err != nil {
		t.Fatal(err)
	}
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}
	requests := make(chan bc.ModelEvidenceCall)
	results := make(chan bc.ModelEvidenceResult)
	worker := adapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	go worker.Run(ctx, bc.ModelEvidencePort{Request: requests, Result: results})
	peer := bc.ModelEvidencePortPeer{Request: requests, Result: results}
	const prefix = "package Demo { port def Service; part def ComponentA; dependency from ComponentA to ComponentB; "
	for i, tc := range []struct {
		name, body, rule string
		affected         []string
	}{
		{"cycle", "part def ComponentB; dependency from ComponentB to ComponentA;", "componentCycles", []string{"Demo::ComponentA", "Demo::ComponentB"}},
		{"api", "part def ComponentB; dependency from ComponentB to Service;", "requiredApis", []string{"Demo::ComponentB", "Demo::Service"}},
		{"corrected", "part def ComponentB { port service : Service; } dependency from ComponentB to Service;", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overlay := []bc.SourceFile{{Path: entry, Contents: prefix + tc.body + " }"}}
			data, _ := json.Marshal(overlay)
			rev := api.UC01RevisionBinding{StageName: "Design", RevisionKey: tc.name, Fingerprint: fmt.Sprintf("%x", sha256.Sum256(data))}
			source := bc.UC01WorkingDraftSource{Revision: rev, Base: bc.BoundModelSelection{Scope: scope, ModelEntry: entry}, Overlay: overlay}
			draft := api.UC01Draft{DraftId: "design", Revision: rev, InputsObserved: true, Slices: []api.UC01ArtifactSlice{{SliceId: "a", ModelPart: api.UC01ModelPartArchitectureAndInterfaces}}}
			seq := int64(i + 1)
			id := "check-" + tc.name
			ledger := bc.UC01ReviewLedger{Working: []api.UC01Draft{draft}, AttemptIds: []string{id}, LastValidationSequence: seq}
			exchange := func(request string) bc.EvidenceExchange {
				return bc.EvidenceExchange{InvocationId: id, RequestId: request}
			}
			reg := bc.UC01DraftValidationRegistration{Exchange: exchange("register"), EffectId: "effect", ExpectedDesignVersion: "old", Source: source, Validation: bc.UC01DraftValidationIdentity{AttemptId: id, Sequence: seq}}
			version := "current"
			obs := bc.UC01DraftRegistrationObservation{Request: bc.UC01DraftRegistrationRead{Exchange: exchange("read"), Registration: reg}, Receipt: &bc.UC01DraftValidationRegistrationReceipt{Registration: reg, Disposition: bc.UC01DraftRegistrationDispositionRegistered, RegisteredDesignVersion: &version, RegisteredLedger: &ledger}, CurrentDesignVersion: &version}
			result, checked := dc.CheckRegisteredReview(ctx, obs, exchange("validate"), peer)
			if tc.rule != "" {
				if checked != nil || result.Offered != nil || result.Outcome != api.UC01OutcomeFailed || result.CheckEvidence == nil || len(result.CheckEvidence.Findings) != 1 {
					t.Fatalf("%+v", result)
				}
				got := result.CheckEvidence.Findings[0]
				if got.Rule != tc.rule || !slices.Equal(got.AffectedElements, tc.affected) {
					t.Fatalf("%+v", got)
				}
				return
			}
			if result.Offered == nil || result.Offered.OfferId != id || result.Offered.Draft.Revision != rev {
				t.Fatalf("corrected: %+v", result)
			}
			if checked == nil || checked.Validation.AttemptId != id || checked.Validation.Checked != rev || checked.Presented != nil || checked.Reviewer.PrincipalId != "" {
				t.Fatalf("invalid handoff %+v", checked)
			}
			result.Current.Working[0].DraftId = "mutated"
			if ledger.Working[0].DraftId != draft.DraftId || checked.Ledger.Working[0].DraftId != draft.DraftId {
				t.Fatal("aliased checkpoint")
			}
			engineer := api.AuthenticatedCaller{PrincipalId: "reviewer", ProjectId: scope.ProjectId, Role: api.CallerRoleEngineer}
			checked.Reviewer = engineer
			handle := dc.NewCheckedReviewHandler(func(ctx context.Context, caller api.AuthenticatedCaller, apply func(*dc.CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
				return apply(checked), nil
			})
			shown, err := handle(ctx, engineer, api.ReadReviewOffer{StageName: rev.StageName})
			if err != nil || shown.Offer == nil || shown.Offer.OfferId != id {
				t.Fatalf("%+v %v", shown, err)
			}
			decision, err := handle(ctx, engineer, api.DecideReviewOffer{OfferId: id, DraftId: draft.DraftId, Choice: owner.UC01DecisionApprove})
			if err != nil || decision.Outcome != api.UC01OutcomeAccepted || len(checked.Ledger.Approved) != 1 || checked.Ledger.Approved[0].ReviewedOffer.Draft.Revision != rev {
				t.Fatalf("%+v %v", decision, err)
			}
			expired, stop := context.WithDeadline(ctx, time.Now().Add(-time.Second))
			defer stop()
			if timed := dc.CheckRegisteredDraft(expired, obs, exchange("timeout"), peer); timed.Offered != nil || timed.Outcome != api.UC01OutcomeTimedOut {
				t.Fatalf("timeout: %+v", timed)
			}
			attempted := make(chan bc.ModelEvidenceCall, 32)
			for i := range 32 {
				dc.CheckRegisteredDraft(expired, obs, exchange(fmt.Sprint(i)), bc.ModelEvidencePortPeer{Request: attempted, Result: results})
			}
			if len(attempted) > 0 {
				t.Fatal("expired context dispatched an orphaned validation")
			}
			overlay[0].Contents += " "
			if stale := dc.CheckRegisteredDraft(ctx, obs, exchange("stale"), peer); stale.Offered != nil || stale.Outcome != api.UC01OutcomeUnavailable {
				t.Fatal("changed bytes accepted")
			}
		})
	}
}
