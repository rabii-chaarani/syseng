package projectRecords

import (
	"encoding/json"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestWorkspaceStandaloneHistory(t *testing.T) {
	var records []standaloneRevisionEnvelope
	var inputs []string
	parent := ""
	for _, point := range []string{"Needs", "Use cases", "Requirements", "Verification cases", "Workflow order", "Model workflow state machine", "Architecture", "Interfaces", "Tech Stack proposal for Architecture", "Focused analysis case", "Completed verification cases"} {
		r := StandaloneRevision{ID: point, Parent: parent, Stage: point, Fingerprint: "digest", Status: "approved", Offer: point, Reviewer: "automatic", Inputs: inputs, Files: []bc.SourceFile{{Path: point + ".sysml"}}}
		if err := json.Unmarshal([]byte(`{"PolicyRevision":"saved-policy"}`), &r); err != nil {
			t.Fatal(err)
		}
		records = append(records, standaloneRevisionEnvelope{Revision: r})
		inputs = append(inputs, point)
		parent = point
	}
	if err := validateStandaloneHistory(records); err != nil {
		t.Fatalf("accepted workspace order rejected: %v", err)
	}
	records[4].Revision.Stage = "Model workflow state machine"
	if err := validateStandaloneHistory(records); err == nil {
		t.Fatal("accepted 5.2 without 5.1")
	}
}
