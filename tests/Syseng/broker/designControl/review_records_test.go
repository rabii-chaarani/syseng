package designcontrol_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCheckedReviewRecords(t *testing.T) {
	for _, revised := range []bool{false, true} {
		caller, state := reviewFixture()
		db := filepath.Join(t.TempDir(), "review.sqlite")
		save := func() {
			err := broker.WithGovernedRecords(t.Context(), db, func(ctx context.Context, g *gateway.OperationGateway) error {
				g.Records.Update <- &bc.ProjectRecordUpdate{Caller: caller, Design: &state.Ledger}
				if result := <-g.Records.Commit; !result.Committed {
					t.Errorf("seed rejected %+v", result)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		save()
		run := func(cmd api.ReviewCommand) api.ReviewReceipt {
			store, err := records.OpenPolicyStore(t.Context(), db)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			handle := dc.NewCheckedReviewHandler(broker.CheckedReviewRecords(store, caller, state.Validation))
			r, err := handle(t.Context(), caller, cmd)
			if err != nil {
				t.Fatal(err)
			}
			return r
		}
		if r := run(api.ReadReviewOffer{StageName: "Requirements"}); r.Offer == nil {
			t.Fatal(r)
		}
		if revised {
			state.Ledger.Working[0].Revision.Fingerprint = "revised"
			save()
		}
		cmd := api.DecideReviewOffer{OfferId: "o", DraftId: "d", Choice: "approve"}
		state.Validation.Completed.ChecksPassed = false
		if r := run(cmd); r.Outcome == api.UC01OutcomeAccepted {
			t.Fatal("replaced validation accepted")
		}
		if state.Validation.Completed.ChecksPassed {
			t.Fatal("saved state mutated current validation")
		}
		state.Validation.Completed.ChecksPassed = true
		if r := run(cmd); (r.Outcome == api.UC01OutcomeAccepted) == revised {
			t.Fatal(r)
		}
		if r := run(cmd); r.Outcome == api.UC01OutcomeAccepted {
			t.Fatal("replayed", r)
		}
		err := broker.WithGovernedRecords(t.Context(), db, func(ctx context.Context, g *gateway.OperationGateway) error {
			got, err := g.ReadEngineerReviewDesign(ctx, caller)
			if err == nil && (len(got.Approved) == 2) == revised {
				t.Errorf("wrong durable approval count %d", len(got.Approved))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
