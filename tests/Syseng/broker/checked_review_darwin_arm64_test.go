//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	cli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestDarwinEngineerReviewCheckedSettlement(t *testing.T) {
	engineer := api.AuthenticatedCaller{PrincipalId: "e", ProjectId: "p", Role: api.CallerRoleEngineer}
	revision := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "r", Fingerprint: "fp"}
	draft := api.UC01Draft{DraftId: "d", Revision: revision, InputsObserved: true, Slices: []api.UC01ArtifactSlice{{SliceId: "s", ModelPart: api.UC01ModelPartNeedsAndUseCases}}}
	state := dc.CheckedReview{Reviewer: engineer, Ledger: bc.UC01ReviewLedger{Working: []api.UC01Draft{draft}, LastValidationSequence: 1, AttemptIds: []string{"o"}},
		Validation: bc.UC01ValidationAttempt{AttemptId: "o", Sequence: 1, Checked: revision, Disposition: bc.UC01ValidationStatePassed, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules}, Completed: &bc.DraftValidationEvent{Sequence: 1, DraftFingerprint: "fp", ChecksPassed: true}}}
	var mu sync.Mutex
	tx := func(_ context.Context, _ api.AuthenticatedCaller, apply func(*dc.CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
		mu.Lock()
		defer mu.Unlock()
		return apply(&state), nil
	}
	read := []string{"review", "offer", "--stage", "Needs"}
	decide := []string{"review", "decide", "--offer-id", "o", "--draft-id", "d", "--choice", "approve"}
	for _, enabled := range []string{"", "1"} {
		t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", enabled)
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		t.Cleanup(cancel)
		h := startGovernedReview(t, ctx, filepath.Join(t.TempDir(), "review.sqlite"), tx)
		socket, ids := h.socket, h.identities
		run := func(c api.AuthenticatedCaller, args []string) api.ReviewReceipt {
			t.Helper()
			ids <- identityResult{caller: c}
			var b bytes.Buffer
			err := cli.RunUnixReview(ctx, args, socket, &b)
			if enabled == "" || c.Role != api.CallerRoleEngineer {
				if err == nil || b.Len() != 0 {
					t.Fatal("unprotected review reached owner", b.String())
				}
				return api.ReviewReceipt{}
			}
			var r api.ReviewReceipt
			if err != nil || json.Unmarshal(b.Bytes(), &r) != nil {
				t.Fatal(err, b.String())
			}
			return r
		}
		r := run(engineer, read)
		if enabled == "" {
			continue
		}
		if r.Offer == nil || r.Offer.OfferId != "o" {
			t.Fatal(r)
		}
		agent := engineer
		agent.Role = api.CallerRoleAgent
		run(agent, decide)
		if run(engineer, decide).Outcome != api.UC01OutcomeAccepted || run(engineer, decide).Outcome != api.UC01OutcomeRejected {
			t.Fatal("expected exactly one approval")
		}
	}
}
