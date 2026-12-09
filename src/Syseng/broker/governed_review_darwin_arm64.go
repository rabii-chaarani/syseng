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
func ServeGovernedReviewUnix(ctx context.Context, socketPath string,
	resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error),
	operationGateway *gateway.OperationGateway) error {
	if operationGateway == nil {
		return errors.New("governed review requires an operation gateway")
	}
	var handlers UnixHandlers
	handlers.SetEngineerReviewHandler(func(ctx context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		return designcontrol.ReadProtectedReview(ctx, caller, command, operationGateway.ReadEngineerReviewDesign)
	})
	return ServeUnix(ctx, socketPath, resolve, handlers)
}
