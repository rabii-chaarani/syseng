package designcontrol

import (
	"context"
	"errors"
	"slices"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// WorkspaceReviews receives the authenticated reviewer from the broker, never from a browser request.
type WorkspaceReviews struct {
	Design  *WorkspaceReader
	Records interface {
		ReadWorkspaceSelection(context.Context, api.AuthenticatedCaller) (api.ApprovalSettings, error)
		SaveWorkspaceSelection(context.Context, api.AuthenticatedCaller, api.ReplaceApprovalPoints) (api.ApprovalSettings, error)
	}
	Enrolled func(context.Context, api.AuthenticatedCaller) bool
	Confirm  func(context.Context, api.AuthenticatedCaller, api.ReplaceApprovalPoints) error
}

func WorkspacePoints() []string { return st.WorkspacePoints() }

func validWorkspaceSettings(settings api.ApprovalSettings) bool {
	return settings.PolicyRevision != "" && st.ValidSelection(settings.Selection)
}

func (w WorkspaceReviews) Current(ctx context.Context, caller api.AuthenticatedCaller) (api.ApprovalSettings, error) {
	var empty api.ApprovalSettings
	if w.Records == nil || w.Enrolled == nil || !w.Enrolled(ctx, caller) ||
		caller.Role != api.CallerRoleEngineer || !identified(caller.PrincipalId, caller.ProjectId) {
		return empty, errors.New("authenticated project engineer required")
	}
	current, err := w.Records.ReadWorkspaceSelection(ctx, caller)
	if err != nil {
		return empty, err
	}
	if !validWorkspaceSettings(current) {
		return empty, errors.New("invalid saved approval settings")
	}
	current.AvailablePoints = WorkspacePoints()
	return current, nil
}

func (w WorkspaceReviews) ConfirmSelection(ctx context.Context, caller api.AuthenticatedCaller, cmd api.ReplaceApprovalPoints) error {
	current, err := w.Current(ctx, caller)
	if err != nil {
		return err
	}
	if w.Confirm == nil || cmd.ExpectedRevision != current.PolicyRevision || !st.ValidSelection(cmd.Selection) {
		return errors.New("approval settings unavailable, invalid or stale; refresh the current settings")
	}
	cmd.Selection.Points = slices.Clone(cmd.Selection.Points)
	return w.Confirm(ctx, caller, cmd)
}

// WorkspaceCheck is supplied by Design Control for the revision under review.
type WorkspaceCheck struct {
	Point          string
	PolicyRevision string
	WithinScope    bool
	Outcome        api.UC01Outcome
}

// RouteDecision selects the next authority. Re-evaluate against current
// settings and evidence before committing any decision.
func RouteDecision(current api.ApprovalSettings, checked WorkspaceCheck) api.DecisionRoute {
	if !checked.WithinScope || checked.Outcome != api.UC01OutcomeAccepted ||
		current.PolicyRevision != checked.PolicyRevision || !validWorkspaceSettings(current) {
		return api.DecisionRouteBlocked
	}
	if !slices.Equal(current.AvailablePoints, WorkspacePoints()) ||
		!slices.Contains(current.AvailablePoints, checked.Point) {
		return api.DecisionRouteBlocked
	}
	if st.RequiresReview(current.Selection, checked.Point) {
		return api.DecisionRouteHumanReview
	}
	return api.DecisionRouteAutomatic
}
