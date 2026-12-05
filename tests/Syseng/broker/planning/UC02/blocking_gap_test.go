package verification_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC02BlockingGapDoesNotStagePartialPlan(t *testing.T) {
	instance := uc02Open(t, func(context.Context, typedSaveInput) (typedSaveOutput, error) {
		return typedSaveOutput{}, errors.New("unorderable request reached the save provider")
	})
	request := uc02SaveRequest()
	request.ScenarioSelections = append(request.ScenarioSelections, "Export")
	request.Observations.Revisions[0].DeclaredLinks = []broker.PrerequisiteLink{
		{Dependent: "Report", Prerequisite: "Review"},
		{Dependent: "Review", Prerequisite: "Report"},
	}

	result, err := instance.SendStartPlanning(context.Background(), request)
	reply := uc02Reply(t, result, err, "closed", "blockingModelGap", request.CallerId)
	expectedDetails := []string{"Cannot determine a valid prerequisite order for the selected tasks"}
	if reply.ReturnedPlan != nil || reply.Record == nil || !reply.Record.Closed ||
		reply.Record.Plan != nil || !slices.Equal(reply.Details, expectedDetails) {
		t.Fatalf("reply %+v must close the request with the ordering gap and no plan", reply)
	}
	for _, step := range result.Trace {
		if step.Name == "SysengUC02Candidate::BuildCandidate::generateCandidate" || step.Name == uc02SaveSite {
			t.Fatalf("blocking request reached %s", step.Name)
		}
	}
}
