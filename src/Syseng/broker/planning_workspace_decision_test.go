package broker_test

import (
	"context"
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func checkDeliveryReviews(t *testing.T, d *broker.WorkspaceDelivery, run func() error, writes *int) error {
	ctx, c := t.Context(), d.Engineer
	if run() == nil || *writes != 0 {
		t.Fatal("missing human approval")
	}
	var points []string
	d.Confirm = func(_ context.Context, r broker.DeliveryReview) error { points = append(points, r.Point); return nil }
	if err := run(); err != nil {
		return err
	}
	if !slices.Equal(points, []string{"Planning Implementation", "Implementation"}) || *writes != 1 {
		t.Fatalf("approvals %v writes %d", points, *writes)
	}
	current, err := d.Reviews.Current(ctx, c)
	if err != nil {
		return err
	}
	_, err = d.Reviews.Records.SaveWorkspaceSelection(ctx, c, api.ReplaceApprovalPoints{ExpectedRevision: current.PolicyRevision, Selection: api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: []string{}}})
	if err != nil {
		return err
	}
	return nil
}
