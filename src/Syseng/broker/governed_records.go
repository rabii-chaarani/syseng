package broker

import (
	"context"
	"errors"

	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
)

// WithGovernedRecords connects the operation gateway and Planning owner to the initialized SQLite project-records service for one callback.
// The gateway is valid only during the callback, which must stop when its context is canceled.
func WithGovernedRecords(ctx context.Context, sqlitePath string, operation func(context.Context, *operationgateway.OperationGateway) error) error {
	if ctx == nil {
		return errors.New("context is nil")
	}
	if sqlitePath == "" {
		return errors.New("sqlite path is required")
	}
	if operation == nil {
		return errors.New("operation is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return runGovernedRecords(ctx, sqlitePath, operation)
}
