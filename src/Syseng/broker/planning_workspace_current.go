package broker

import (
	"context"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (h *PlanningHost) currentDelivery(ctx context.Context, d WorkspaceDelivery) (DeliveryReview, api.ApprovalSettings, error) {
	var r DeliveryReview
	var settings api.ApprovalSettings
	if h == nil || h.owner == nil || d.Current == nil || !bc.PlanningAdmissionEnabled() {
		return r, settings, errDelivery
	}
	settings, err := h.owner.WorkspaceReview(ctx, d.Reviews, d.Engineer, api.ReadApprovalPoints{})
	if err != nil {
		return r, settings, err
	}
	design, err := d.Current(ctx)
	if err != nil {
		return r, settings, err
	}
	if ctx.Err() != nil || !design.ForEngineer(d.Engineer) {
		return r, settings, errDelivery
	}
	design.Start.ScenarioSelections = slices.Clone(design.Start.ScenarioSelections)
	return DeliveryReview{Design: design, PolicyRevision: settings.PolicyRevision}, settings, nil
}
