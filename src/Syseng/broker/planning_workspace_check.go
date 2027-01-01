package broker

import (
	"context"
	"reflect"
)

func (h *PlanningHost) checkDelivery(ctx context.Context, d WorkspaceDelivery, r DeliveryReview) error {
	current, _, err := h.currentDelivery(ctx, d)
	if err != nil {
		return err
	}
	if current.PolicyRevision != r.PolicyRevision || !reflect.DeepEqual(current.Design, r.Design) {
		return errDelivery
	}
	if r.Plan != nil {
		plan, err := h.owner.WorkspaceSavedPlan(ctx, d.Engineer, r.RequestID, current.Design.Start)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(plan, r.Plan) {
			return errDelivery
		}
	}
	return ctx.Err()
}
