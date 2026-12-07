package broker

import (
	"context"
	"errors"

	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// WithGovernedRecords connects an operation gateway to the initialized SQLite project-records service for one callback.
// The gateway is valid only during the callback, which must stop when its context is canceled.
func WithGovernedRecords(
	ctx context.Context,
	sqlitePath string,
	operation func(context.Context, *operationgateway.OperationGateway) error,
) error {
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

	connections := NewConnections()
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	recordsReady := make(chan struct{})
	recordsDone := make(chan error, 1)
	go func() {
		recordsDone <- projectrecords.RunWithReadiness(runCtx, sqlitePath, connections.SysengBrokerProjectRecordsAccess, recordsReady)
	}()
	select {
	case <-recordsReady:
	case startupErr := <-recordsDone:
		if err := ctx.Err(); err != nil {
			return err
		}
		return startupErr
	case <-ctx.Done():
	}
	if err := ctx.Err(); err != nil {
		cancel()
		<-recordsDone
		return err
	}

	operationDone := make(chan error, 1)
	go func() {
		operationDone <- operation(runCtx, &operationgateway.OperationGateway{
			Records: connections.SysengBrokerGatewayRecords,
		})
	}()

	var operationErr, recordsErr error
	providerStoppedFirst := false
	select {
	case operationErr = <-operationDone:
		cancel()
		recordsErr = <-recordsDone
	case recordsErr = <-recordsDone:
		providerStoppedFirst = true
		cancel()
		operationErr = <-operationDone
	case <-ctx.Done():
		cancel()
		operationErr = <-operationDone
		recordsErr = <-recordsDone
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if providerStoppedFirst && recordsErr == nil {
		recordsErr = errors.New("project records stopped before the operation completed")
	}
	if errors.Is(recordsErr, context.Canceled) {
		recordsErr = nil
	}
	if recordsErr != nil && errors.Is(operationErr, context.Canceled) {
		operationErr = nil
	}
	return errors.Join(recordsErr, operationErr)
}
