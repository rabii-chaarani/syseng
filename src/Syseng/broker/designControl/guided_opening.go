package designcontrol

import (
	"encoding/json"
	"slices"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func guideInterview(request api.DesignCall, trace *OpeningDesignTrace) error {
	if trace.CaptureAction == "" {
		trace.Question = missingAnswer(request.NeedsInput)
		return nil
	}
	// Snapshot nested lists and optional fields before handing the draft to the next stage.
	data, err := json.Marshal(api.UC01CapturedNeeds{Statement: *request.ProblemInput, Answers: *request.NeedsInput})
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &trace.Captured)
}

func missingAnswer(n *api.UC01NeedsInformation) string {
	switch {
	case n == nil || n.ProblemContext == nil || *n.ProblemContext == "":
		return "In what context does the problem occur?"
	case len(n.AffectedStakeholders) == 0 || slices.Contains(n.AffectedStakeholders, ""):
		return "Which stakeholders are affected?"
	case len(n.DesiredOutcomes) == 0 || slices.Contains(n.DesiredOutcomes, "") || len(n.DesiredOutcomes) < len(n.Rationale):
		return "What outcome does each stakeholder need?"
	default:
		return "What is the rationale for each desired outcome?"
	}
}
