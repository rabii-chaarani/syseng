package broker

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// WorkspaceDelivery is supplied by the protected launcher, never by the agent.
// Current reloads the active final checkpoint under the project read fence.
// Execute must enforce the project permission and exact target at the write,
// including reconciliation of earlier attempts. Verify independently inspects
// the delivered change and test evidence for that revision.
type WorkspaceDelivery struct {
	Engineer  api.AuthenticatedCaller
	Reviews   dc.WorkspaceReviews
	Current   func(context.Context) (dc.ValidatedDesign, error)
	Confirm   func(context.Context, DeliveryReview) error
	Authorize func(context.Context, DeliveryReview) error
	Execute   func(context.Context, DeliveryReview) (string, error)
	Verify    func(context.Context, DeliveryReview, string) (string, api.UC01Outcome, error)
}

type DeliveryReview struct {
	Design                                           dc.ValidatedDesign
	Point, PolicyRevision, RequestID, TargetRevision string
	Plan                                             *bc.ImplementationPlan
}

var errDelivery = errors.New("workspace delivery requires current validation and project authority")

// PlanWorkspace starts UC02 from the validated selection only. A blocker
// remains a UC02 reply, including its request ID for normal continuation.
func (h *PlanningHost) PlanWorkspace(ctx context.Context, d WorkspaceDelivery, publish func(context.Context, api.PlanningReply) error, received <-chan api.PlanningReply) error {
	if publish == nil || received == nil {
		return errDelivery
	}
	r, _, err := h.currentDelivery(ctx, d)
	if err != nil {
		return err
	}
	var delivery planningDelivery
	if err := delivery.run(ctx, h.owner, d.Engineer, r.Design.Start); err != nil {
		return err
	}
	if err := h.checkDelivery(ctx, d, r); err != nil {
		return err
	}
	if err := publish(ctx, delivery.reply.(api.PlanningReply)); err != nil {
		return err
	}
	return delivery.settle(ctx, received)
}
