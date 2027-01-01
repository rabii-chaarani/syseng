package broker_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func addPlanningStages(t *testing.T, f *dc.StandaloneFinal) {
	q := &f.Qualification
	var inputs []string
	parts := []api.UC01ModelPart{api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartRequirements, api.UC01ModelPartVerificationCases, api.UC01ModelPartBehaviour, api.UC01ModelPartBehaviour, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartVerificationCases}
	for i, part := range parts {
		file := bc.SourceFile{Path: fmt.Sprintf("stage%d.sysml", i), Contents: "test"}
		r := st.Revision{ID: fmt.Sprintf("r%d", i), Parent: q.Revision, Stage: dc.WorkspacePoints()[i], Status: "approved", PolicyRevision: f.Settings.PolicyRevision, Reviewer: f.Reviewer.PrincipalId, Offer: fmt.Sprintf("o%d", i), Files: []bc.SourceFile{file}, Inputs: inputs}
		if i == len(parts)-1 {
			r.ID = "v1"
		}
		data, err := json.Marshal([]any{q.Design, r.Stage, inputs, r.Files})
		if err != nil {
			t.Fatal(err)
		}
		r.Fingerprint = fmt.Sprintf("%x", sha256.Sum256(data))
		q.Files = append(q.Files, st.Artifact{Path: file.Path, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(file.Contents))), Parts: []api.UC01ModelPart{part}})
		inputs = append(inputs, r.ID)
		f.History = append(f.History, r)
		q.Revision, q.Fingerprint = r.ID, r.Fingerprint
	}
	q.Scenarios = []st.Scenario{{Name: "Task03", Schedule: "declared", Inputs: "test", Expected: map[string]string{"result": "ok"}}}
}
