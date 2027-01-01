package broker

import (
	"context"
	"errors"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (d WorkspaceDelivery) decide(ctx context.Context, settings api.ApprovalSettings, r DeliveryReview) error {
	route := dc.RouteDecision(settings, dc.WorkspaceCheck{Point: r.Point, PolicyRevision: r.PolicyRevision, WithinScope: true, Outcome: api.UC01OutcomeAccepted})
	switch route {
	case api.DecisionRouteAutomatic:
		return nil
	case api.DecisionRouteHumanReview:
		if d.Confirm != nil {
			return d.Confirm(ctx, r)
		}
	}
	return errors.New("current engineer approval required for " + r.Point)
}

func (h *PlanningHost) reviewDelivery(ctx context.Context, d WorkspaceDelivery, settings api.ApprovalSettings, r DeliveryReview, target string) error {
	r.Point = "Planning Implementation"
	if err := d.decide(ctx, settings, r); err != nil {
		return err
	}
	if err := h.checkDelivery(ctx, d, r); err != nil {
		return err
	}
	r.Point, r.TargetRevision = "Implementation", target
	if err := d.Authorize(ctx, r); err != nil {
		return err
	}
	return d.decide(ctx, settings, r)
}
