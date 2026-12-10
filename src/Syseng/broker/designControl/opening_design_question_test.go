package designcontrol

import (
	"testing"

	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var capturedOpening = OpeningDesignTrace{CaptureAction: "captureRequiredInformation", OrderAction: "selectOrder"}

func completeOpeningQuestion() owner.UC01DesignResult {
	return owner.UC01DesignResult{
		Outcome:       contracts.UC01OutcomeQuestion,
		Reason:        "the next selected stage is awaiting its inputs",
		StageEvidence: &owner.UC01SequenceResult{},
	}
}

func missingNeedsQuestion() owner.UC01DesignResult {
	return owner.UC01DesignResult{Outcome: contracts.UC01OutcomeQuestion, Reason: "required needs information is missing"}
}

func TestOpeningDesignQuestionRefusesMissingOrUnexpectedEvidence(t *testing.T) {
	complete := completeOpeningQuestion()
	for _, tc := range []struct {
		name  string
		reply owner.UC01DesignResult
		trace OpeningDesignTrace
	}{
		{name: "absent capture and order", reply: complete},
		{name: "absent order", reply: complete, trace: OpeningDesignTrace{CaptureAction: capturedOpening.CaptureAction}},
		{name: "absent provisional evidence", reply: owner.UC01DesignResult{Outcome: complete.Outcome, Reason: complete.Reason}, trace: capturedOpening},
		{name: "unexpected question", reply: owner.UC01DesignResult{Outcome: complete.Outcome, Reason: "unexpected"}},
		{name: "capture on missing needs", reply: missingNeedsQuestion(), trace: capturedOpening},
	} {
		t.Run(tc.name, func(t *testing.T) {
			staged, err := stageOpeningDesign("native-interview", tc.reply, tc.trace)
			if err == nil || staged != nil {
				t.Fatalf("unexpected publication: %#v, %v", staged, err)
			}
		})
	}
}

func TestOpeningDesignQuestionKeepsOnlyQuestionAndReason(t *testing.T) {
	for _, tc := range []struct {
		reply owner.UC01DesignResult
		trace OpeningDesignTrace
	}{
		{reply: missingNeedsQuestion()},
		{reply: completeOpeningQuestion(), trace: capturedOpening},
	} {
		staged, err := stageOpeningDesign("native-interview", tc.reply, tc.trace)
		if err != nil {
			t.Fatal(err)
		}
		want := contracts.DesignReply{Outcome: tc.reply.Outcome, Reason: tc.reply.Reason}
		if staged.Reply != want {
			t.Fatalf("unexpected projected result: %#v", staged)
		}
	}
}
