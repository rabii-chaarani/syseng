package contracts

import "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"

// ReviewPreset represents SysengUC01ProjectReview::ReviewPreset.
type ReviewPreset string

const (
	ReviewPresetHuman      ReviewPreset = "human"
	ReviewPresetAutonomous ReviewPreset = "autonomous"
	ReviewPresetCustom     ReviewPreset = "custom"
)

// ApprovalSelection represents SysengWorkspaceInterface::ApprovalSelection.
type ApprovalSelection struct {
	Preset ReviewPreset            `json:"preset"`
	Points modelvalue.List[string] `json:"points"`
}

func (ApprovalSelection) ModelType() string { return "SysengWorkspaceInterface::ApprovalSelection" }

// ApprovalSettings represents SysengWorkspaceInterface::ApprovalSettings.
type ApprovalSettings struct {
	PolicyRevision  string                      `json:"policyRevision"`
	AvailablePoints modelvalue.Nonempty[string] `json:"availablePoints"`
	Selection       ApprovalSelection           `json:"selection"`
}

func (ApprovalSettings) ModelType() string { return "SysengWorkspaceInterface::ApprovalSettings" }

// ReadApprovalPoints represents SysengWorkspaceInterface::ReadApprovalPoints.
type ReadApprovalPoints struct {
}

func (ReadApprovalPoints) ModelType() string { return "SysengWorkspaceInterface::ReadApprovalPoints" }
func (ReadApprovalPoints) IsReviewCommand()  {}

// ReplaceApprovalPoints represents SysengWorkspaceInterface::ReplaceApprovalPoints.
type ReplaceApprovalPoints struct {
	ExpectedRevision string            `json:"expectedRevision"`
	Selection        ApprovalSelection `json:"selection"`
}

func (ReplaceApprovalPoints) ModelType() string {
	return "SysengWorkspaceInterface::ReplaceApprovalPoints"
}
func (ReplaceApprovalPoints) IsReviewCommand() {}

// DecisionRoute represents SysengUC01ProjectReview::DecisionRoute.
type DecisionRoute string

const (
	DecisionRouteBlocked     DecisionRoute = "blocked"
	DecisionRouteHumanReview DecisionRoute = "humanReview"
	DecisionRouteAutomatic   DecisionRoute = "automatic"
)
