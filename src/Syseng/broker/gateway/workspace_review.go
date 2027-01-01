package gateway

import (
	"context"
	"errors"
	"os"
	"slices"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (g *OperationGateway) WorkspaceReview(ctx context.Context, owner dc.WorkspaceReviews, caller api.AuthenticatedCaller, cmd api.ReviewCommand) (api.ApprovalSettings, error) {
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
		return api.ApprovalSettings{}, errors.New("workspace is disabled")
	}
	if g == nil || ctx == nil || caller.Role != api.CallerRoleEngineer {
		return api.ApprovalSettings{}, errors.New("engineer review channel required")
	}
	switch request := cmd.(type) {
	case api.ReadApprovalPoints:
		return owner.Current(ctx, caller)
	case api.ReplaceApprovalPoints:
		return g.replaceWorkspacePoints(ctx, owner, caller, request)
	default:
		return api.ApprovalSettings{}, errors.New("unsupported workspace review")
	}
}

func (g *OperationGateway) replaceWorkspacePoints(ctx context.Context, owner dc.WorkspaceReviews, caller api.AuthenticatedCaller, request api.ReplaceApprovalPoints) (api.ApprovalSettings, error) {
	request.Selection.Points = slices.Clone(request.Selection.Points)
	if err := owner.ConfirmSelection(ctx, caller, request); err != nil {
		return api.ApprovalSettings{}, err
	}
	if err := g.acquireAdmission(ctx); err != nil {
		return api.ApprovalSettings{}, err
	}
	defer g.releaseAdmission()
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" || !owner.Enrolled(ctx, caller) {
		return api.ApprovalSettings{}, errors.New("workspace authority changed before saving")
	}
	saved, err := owner.Records.SaveWorkspaceSelection(ctx, caller, request)
	if err != nil {
		return api.ApprovalSettings{}, err
	}
	saved.AvailablePoints = dc.WorkspacePoints()
	return saved, nil
}
