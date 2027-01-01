package gateway

import (
	"context"
	"errors"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
)

func (g *OperationGateway) ReadWorkspace(ctx context.Context, reader dc.WorkspaceReader, who api.AuthenticatedCaller, q api.ReadWorkspace) (api.WorkspaceStatus, error) {
	var none api.WorkspaceStatus
	unavailable := errors.New("workspace design unavailable")
	if g == nil || ctx == nil || os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
		return none, unavailable
	}
	status, err := reader.Read(ctx, who, q)
	if err != nil || ctx.Err() != nil || os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
		return none, unavailable
	}
	return status, nil
}
