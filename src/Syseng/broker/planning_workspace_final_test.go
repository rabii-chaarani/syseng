package broker_test

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"

	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func planningSnapshot(t *testing.T, store *records.PolicyStore, c api.AuthenticatedCaller) *planningFixture {
	settings, err := store.ReadWorkspaceSelection(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	settings.AvailablePoints = dc.WorkspacePoints()
	f := dc.StandaloneFinal{Settings: settings, Reviewer: c}
	f.Qualification.Design = "D"
	addPlanningStages(t, &f)
	f.Check = func(context.Context, []bc.SourceFile, bool) ([]map[string]string, error) {
		return []map[string]string{{"result": "ok"}}, nil
	}

	f.Prompt = func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
		if stage == "Final validation" {
			return "confirmed", nil
		}
		return "approved", nil
	}
	design := &planningFixture{store: store, final: f}
	enrollPlanningFixture(t, design)
	return design
}
