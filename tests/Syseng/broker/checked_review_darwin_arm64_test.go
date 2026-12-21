//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"path/filepath"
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
	database := filepath.Join(t.TempDir(), "review.sqlite")
	seedStartupDrafts(t, t.Context(), database, engineer, &state.Ledger, api.AuthenticatedCaller{ProjectId: "other", PrincipalId: "other", Role: api.CallerRoleEngineer}, startupWorkingDraft("other"))
	store, err := records.OpenPolicyStore(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	tx := broker.CheckedReviewRecords(store, engineer, state.Validation)
	read := []string{"review", "offer", "--stage", "Needs"}
	decide := []string{"review", "decide", "--offer-id", "o", "--draft-id", "d", "--choice", "approve"}
	for _, enabled := range []string{"", "1"} {
		t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", enabled)
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		t.Cleanup(cancel)
		h := startGovernedReview(t, ctx, database, tx)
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
