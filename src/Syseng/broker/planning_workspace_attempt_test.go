package broker_test

import (
	"context"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func checkWorkspaceImplementation(t *testing.T, h *broker.PlanningHost, d broker.WorkspaceDelivery, id string) error {
	ctx := t.Context()
	writes := 0
	run := func() error { return h.ImplementWorkspace(ctx, d, id, "base") }

	d.Authorize = func(context.Context, broker.DeliveryReview) error { return nil }
	d.Execute = func(_ context.Context, r broker.DeliveryReview) (string, error) {
		if r.TargetRevision != "base" || r.RequestID != id || len(r.Plan.Tasks) != 1 {
			t.Fatalf("wrong work %+v", r)
		}
		writes++
		return "delivered", nil
	}
	d.Verify = func(context.Context, broker.DeliveryReview, string) (string, api.UC01Outcome, error) {
		return "delivered", api.UC01OutcomeAccepted, nil
	}
	if err := checkDeliveryReviews(t, &d, run, &writes); err != nil {
		return err
	}
	d.Confirm = nil
	checkDeliveryDenials(t, &d, run, &writes)
	return nil
}
