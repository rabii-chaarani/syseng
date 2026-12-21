//go:build darwin && arm64

package broker

import (
	"context"
	"errors"
	"net"

	designcontrol "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ServeGovernedReviewUnix serves protected review using the gateway supervised
// by WithGovernedRecords. The existing review flag controls registration.
// Supply one project-scoped transaction for checked decisions. Without one,
// the route can only inspect the current working draft.
func ServeGovernedReviewUnix(ctx context.Context, socketPath string,
	resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error),
	operationGateway *gateway.OperationGateway, tx ...designcontrol.ReviewTransaction) error {
	if operationGateway == nil {
		return errors.New("governed review requires an operation gateway")
	}
	if len(tx) > 1 || (len(tx) == 1 && tx[0] == nil) {
		return errors.New("governed review requires one valid transaction when enabled")
	}
	var handlers UnixHandlers
	if len(tx) == 1 {
		handlers.SetEngineerReviewHandler(designcontrol.NewCheckedReviewHandler(tx[0]))
		return ServeUnix(ctx, socketPath, resolve, handlers)
	}
	handlers.SetEngineerReviewHandler(func(ctx context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		return designcontrol.ReadProtectedReview(ctx, caller, command, operationGateway.ReadEngineerReviewDesign)
	})
	return ServeUnix(ctx, socketPath, resolve, handlers)
}

// ServeGovernedReviewUnixWithRoute opts one protected Unix channel into both
// ordinary and final review. The routed handler uses the Records owner to
// choose a lane and keeps any route failure fail-closed.
func ServeGovernedReviewUnixWithRoute(ctx context.Context, socketPath string,
	resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error),
	operationGateway *gateway.OperationGateway, routes designcontrol.ReviewRouteStore,
	ordinary, final designcontrol.ReviewHandler) error {
	if operationGateway == nil {
		return errors.New("governed review requires an operation gateway")
	}
	if routes == nil || ordinary == nil || final == nil {
		return errors.New("governed review route is unavailable")
	}
	var handlers UnixHandlers
	handlers.SetEngineerReviewHandler(designcontrol.NewRoutedReviewHandler(routes, ordinary, final))
	return ServeUnix(ctx, socketPath, resolve, handlers)
}
