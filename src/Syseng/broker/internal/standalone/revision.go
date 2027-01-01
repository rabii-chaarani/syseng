package standalone

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"slices"
)

type Revision struct {
	ID, Parent, Stage, Fingerprint, Status, Offer, Reviewer string
	PolicyRevision                                          string
	Files                                                   []bc.SourceFile
	Inputs                                                  []string
	Findings                                                []string
}

func Stages() []string {
	return []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"}
}

// StagesFor preserves the grouped pilot schedule for histories created before workspace mode.
func StagesFor(first Revision) []string {
	if first.PolicyRevision == "" {
		return Stages()
	}
	points := WorkspacePoints()
	return append(points[:11], "Final validation")
}

func WorkspacePoints() []string {
	return []string{"Needs", "Use cases", "Requirements", "Verification cases",
		"Workflow order", "Model workflow state machine", "Architecture", "Interfaces",
		"Tech Stack proposal for Architecture", "Focused analysis case", "Completed verification cases",
		"Scenario agreement", "Final validation", "Planning Implementation", "Implementation"}
}

func ValidSelection(selection api.ApprovalSelection) bool {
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

func RequiresReview(selection api.ApprovalSelection, point string) bool {
	switch selection.Preset {
	case api.ReviewPresetAutonomous:
		return point == "Needs" || point == "Use cases"
	case api.ReviewPresetCustom:
		return slices.Contains(selection.Points, point)
	default:
		return true
	}
}
