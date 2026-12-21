package designcontrol

import (
	"reflect"
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestGuidedOpening(t *testing.T) {
	problem, context := "Prevent missed alarms", "Night shift"
	request := api.DesignCall{ProblemInput: &api.DesignInput{Text: &problem, SupportingMaterialReferences: []string{"log:7"}}}
	dispatch := func() bc.WorkflowDispatch { return bc.WorkflowDispatch{InvocationId: "interview", Request: request} }
	check := func(focus string) *api.UC01CapturedNeeds {
		t.Helper()
		staged, trace, err := GuidedOpeningDesign(t.Context(), dispatch())
		if err != nil {
			t.Fatal(err)
		}
		reply := staged.Reply.(api.DesignReply)
		if reply.Outcome != api.UC01OutcomeQuestion || reply.StageEvidence != nil || reply.FinalEvidence != nil || len(staged.Effects) != 1 || !strings.Contains(reply.Reason, focus) || (trace.Captured != nil) != (focus == "next selected stage") {
			t.Fatalf("%+v %+v", reply, trace)
		}
		return trace.Captured
	}
	legacy, _, err := OpeningDesign(t.Context(), dispatch())
	if err != nil || legacy.Reply.(api.DesignReply).Reason != "required needs information is missing" {
		t.Fatalf("%+v %v", legacy, err)
	}
	check("context")
	answers := &api.UC01NeedsInformation{ProblemContext: &context}
	request.NeedsInput = answers
	check("stakeholder")
	answers.AffectedStakeholders = []string{"operators"}
	check("outcome")
	answers.DesiredOutcomes = []string{"hear alarm", "respond"}
	answers.Rationale = []string{"awareness"}
	check("rationale")
	answers.Rationale = append(answers.Rationale, "safety")
	answers.Examples = []string{"high heat"}
	answers.KnownConstraints = []string{"limited power"}
	answers.SignsOfSuccess = []string{"acknowledged"}
	answers.OpenQuestions = []string{"which sound?"}
	draft := check("next selected stage")
	if !reflect.DeepEqual(*draft, api.UC01CapturedNeeds{Statement: *request.ProblemInput, Answers: *answers}) {
		t.Fatalf("lost answers: %+v", draft)
	}
	answers.Examples[0] = "edited"
	problem = "changed"
	if draft.Answers.Examples[0] != "high heat" || *draft.Statement.Text != "Prevent missed alarms" {
		t.Fatal("capture aliases request")
	}
}
