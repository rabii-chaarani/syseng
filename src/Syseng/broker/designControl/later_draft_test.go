package designcontrol

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"slices"
	"strings"
	"testing"
)

func TestLaterDraft(t *testing.T) {
	needs := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "r1", Fingerprint: "fp1"}
	approved := api.UC01Draft{DraftId: "d1", Revision: needs}
	ledger := bc.UC01ReviewLedger{Approved: []bc.UC01ApprovedDraft{{ReviewedOffer: api.UC01ApprovalOffer{OfferId: "a1", Draft: approved}}}}
	for _, custom := range [][]string{nil, {"Needs", "Architecture", "Tests", "Final validation"}} {
		schedule, err := DraftSchedule(t.Context(), custom, ledger)
		if err != nil {
			t.Fatal(err)
		}
		want := custom
		if want == nil {
			want = []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"}
		}
		if !slices.Equal(schedule.EffectiveOrder, want) || !slices.Equal(schedule.PendingStages, want[1:len(want)-1]) {
			t.Fatalf("%+v", schedule)
		}
		next := want[1]
		read := bc.UC01DraftReadSet{CurrentStage: next, Request: bc.UC01DraftPreparationRead{StageName: next}, Schedule: &schedule, ApprovedInputs: []api.UC01RevisionBinding{needs}}
		draft := api.UC01Draft{Revision: api.UC01RevisionBinding{StageName: next}, InputsObserved: true, Inputs: []api.UC01RevisionBinding{needs}}
		answer := "local only"
		discussion := owner.UC01StageDiscussion{InterviewRequested: true, Material: &api.DesignInput{Text: &answer, SupportingMaterialReferences: []string{"spec"}}}
		got, reason := PrepareLaterDraft(read, ledger, draft, discussion)
		if got == nil || reason != "" || !slices.Equal(got.Inputs, []api.UC01RevisionBinding{needs}) || *got.AuthoringMaterial.Text != answer || got.AuthoringMaterial.SupportingMaterialReferences[0] != "spec" {
			t.Fatalf("%+v %s", got, reason)
		}
		block := func(want string) {
			t.Helper()
			if got, reason := PrepareLaterDraft(read, ledger, draft, discussion); got != nil || !strings.Contains(reason, want) {
				t.Fatalf("%+v %s", got, reason)
			}
		}
		read.Predecessor = &needs
		block("predecessor")
		read.Predecessor = nil
		discussion.Unresolved = true
		block("decision")
		discussion.Unresolved = false
		discussion.Material = nil
		block("interview")
		discussion.InterviewRequested = false
		draft.Inputs[0].Fingerprint = "stale"
		block("input")
		read.ApprovedInputs[0].Fingerprint = "stale"
		block("input")
		draft.Revision.StageName = want[2]
		block("stage")
	}
}
