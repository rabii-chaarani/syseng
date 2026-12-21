package designcontrol

import (
	"context"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ReviewRouteStore chooses the final lane from project Records. The final
// handler still rechecks the same schedule or reservation inside FinalReview.
type ReviewRouteStore interface {
	FinalReviewRoute(context.Context, api.AuthenticatedCaller, api.ReviewCommand) (bool, error)
}

// ReviewHandler is one protected review command handler.
type ReviewHandler func(context.Context, api.AuthenticatedCaller, api.ReviewCommand) (api.ReviewReceipt, error)

// NewRoutedReviewHandler sends each request to exactly one owner. A route
// lookup error is returned without trying the other owner.
func NewRoutedReviewHandler(routes ReviewRouteStore, ordinary, final ReviewHandler) ReviewHandler {
	return func(ctx context.Context, caller api.AuthenticatedCaller, command api.ReviewCommand) (api.ReviewReceipt, error) {
		if ctx == nil || caller.Role != api.CallerRoleEngineer || !identified(caller.PrincipalId, caller.ProjectId) || routes == nil {
			return unavailableReview("protected engineer review unavailable"), nil
		}
		if err := ctx.Err(); err != nil {
			return api.ReviewReceipt{}, err
		}
		useFinal, err := routes.FinalReviewRoute(ctx, caller, command)
		if err != nil {
			return api.ReviewReceipt{}, err
		}
		handler := ordinary
		if useFinal {
			handler = final
		}
		if handler == nil {
			return unavailableReview("protected review route unavailable"), nil
		}
		return handler(ctx, caller, command)
	}
}
