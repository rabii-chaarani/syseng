package broker

import (
	"context"
	"strings"
)

// ImplementWorkspace reviews the saved output and the proposed target separately.
// No review decision grants permission to change the project.
func (h *PlanningHost) ImplementWorkspace(ctx context.Context, d WorkspaceDelivery, id, target string) error {
	if strings.TrimSpace(target) == "" || d.Authorize == nil || d.Execute == nil || d.Verify == nil {
		return errDelivery
	}
	r, settings, err := h.currentDelivery(ctx, d)
	if err != nil {
		return err
	}
	r.RequestID = id
	r.Plan, err = h.owner.WorkspaceSavedPlan(ctx, d.Engineer, id, r.Design.Start)
	if err != nil {
		return err
	}
	if err := h.reviewDelivery(ctx, d, settings, r, target); err != nil {
		return err
	}
	r.Point, r.TargetRevision = "Implementation", target
	return h.executeDelivery(ctx, d, r)
}
