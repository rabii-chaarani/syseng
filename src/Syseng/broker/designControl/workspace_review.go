package designcontrol

import (
	"context"
	"errors"
	"slices"
	"strings"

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

func WorkspacePoints() []string {
	return []string{"Needs", "Use cases", "Requirements", "Verification cases",
		"Workflow order", "Model workflow state machine", "Architecture", "Interfaces",
		"Tech Stack proposal for Architecture", "Focused analysis case", "Completed verification cases",
		"Scenario agreement", "Final validation", "Planning Implementation", "Implementation"}
}

func validSelection(selection api.ApprovalSelection) bool {
	switch selection.Preset {
	case api.ReviewPresetHuman, api.ReviewPresetAutonomous:
		return len(selection.Points) == 0
	case api.ReviewPresetCustom:
		if selection.Points == nil {
			return false
		}
		available := WorkspacePoints()
		for i, name := range selection.Points {
			if !slices.Contains(available, name) || slices.Contains(selection.Points[:i], name) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func (w WorkspaceReviews) Current(ctx context.Context, caller api.AuthenticatedCaller) (api.ApprovalSettings, error) {
	var empty api.ApprovalSettings
	if w.Records == nil || w.Enrolled == nil || !w.Enrolled(ctx, caller) || caller.Role != api.CallerRoleEngineer || strings.TrimSpace(caller.PrincipalId) == "" || strings.TrimSpace(caller.ProjectId) == "" {
		return empty, errors.New("authenticated project engineer required")
	}
	current, err := w.Records.ReadWorkspaceSelection(ctx, caller)
	if err != nil {
		return empty, err
	}
	if current.PolicyRevision == "" || !validSelection(current.Selection) {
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
	if w.Confirm == nil || cmd.ExpectedRevision != current.PolicyRevision || !validSelection(cmd.Selection) {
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
		current.PolicyRevision == "" || current.PolicyRevision != checked.PolicyRevision {
		return api.DecisionRouteBlocked
	}
	if !slices.Equal(current.AvailablePoints, WorkspacePoints()) ||
		!slices.Contains(current.AvailablePoints, checked.Point) || !validSelection(current.Selection) {
		return api.DecisionRouteBlocked
	}
	if requiresReview(current.Selection, checked.Point) {
		return api.DecisionRouteHumanReview
	}
	return api.DecisionRouteAutomatic
}

func requiresReview(selection api.ApprovalSelection, point string) bool {
	switch selection.Preset {
	case api.ReviewPresetAutonomous:
		return point == "Needs" || point == "Use cases"
	case api.ReviewPresetCustom:
		return slices.Contains(selection.Points, point)
	default:
		return true
	}
}
