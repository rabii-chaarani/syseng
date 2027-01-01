package broker_test

import (
	"context"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (f *planningFixture) persistStages(t *testing.T, effect func(func(context.Context) error) error) {
	var head string
	for _, r := range f.final.History {
		offer, reviewer := r.Offer, r.Reviewer
		r.Offer, r.Reviewer = "", ""
		for _, status := range []string{"validating", "pending", "approved"} {
			r.Status = status
			if status == "pending" {
				r.Offer = offer
			}
			if status == "approved" {
				r.Reviewer = reviewer
			}
			if err := effect(func(ctx context.Context) error {
				return f.store.SaveStandalone(ctx, f.author, f.final.Qualification.Design, api.UC01CapturedNeeds{}, head, r)
			}); err != nil {
				t.Fatal(r.Stage, status, err)
			}
			head = r.ID
		}
	}
}

func changeDeliveryPolicy(t *testing.T, d *broker.WorkspaceDelivery) {
	settings, err := d.Reviews.Current(t.Context(), d.Engineer)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Reviews.Records.SaveWorkspaceSelection(t.Context(), d.Engineer, api.ReplaceApprovalPoints{ExpectedRevision: settings.PolicyRevision, Selection: api.ApprovalSelection{Preset: api.ReviewPresetHuman}})
	if err != nil {
		t.Fatal(err)
	}
}
