package broker

import (
	"context"
	"errors"
	"strings"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (h *PlanningHost) executeDelivery(ctx context.Context, d WorkspaceDelivery, r DeliveryReview) error {
	if err := d.Authorize(ctx, r); err != nil {
		return err
	}
	if err := h.checkDelivery(ctx, d, r); err != nil {
		return err
	}
	delivered, err := d.Execute(ctx, r)
	if err != nil {
		return err
	}
	if strings.TrimSpace(delivered) == "" {
		return errors.New("missing delivered revision")
	}
	tested, outcome, err := d.Verify(ctx, r, delivered)
	if err != nil {
		return err
	}
	if outcome != api.UC01OutcomeAccepted || tested != delivered {
		return errors.New("passing tests required on the delivered revision")
	}
	return h.checkDelivery(ctx, d, r)
}
