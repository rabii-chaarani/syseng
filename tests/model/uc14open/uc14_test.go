package uc14open

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var examinationInputs = []string{"../../model/architecture/system.sysml", "../../model/needs", "../../model/use_cases/UC14.sysml"}

const examinationWorkflow = "../../model/behaviour/workflows/UC14"
const examinationData = "testdata/UC14/"

type examination struct {
	Name, Terminal           string
	Blocked, Gap, Redispatch bool
	Drafts                   int
	Pins                     []string
}

func (c examination) verifyRoute(t *testing.T, tokens []string) {
	t.Helper()
	want := []string{"requestScopedEvidence", "examine"}
	if c.Blocked || c.Terminal == "blocked" {
		want = append(want, "reportBlocked", "askEngineerForInformation")
	} else {
		draft := "draftSupportedModel"
		if c.Gap {
			draft = "draftWithExplicitGaps"
		}
		want = append(want, "examineScopedSources", "returnEvidenceToAgent", draft)
	}
	for i := range c.Drafts {
		if i > 0 {
			want = append(want, "reviseFromCorrections")
		}
		want = append(want, "submitExactDraft", "checkSubmittedContents", "returnValidationToAgent", "presentDraftEvidenceGapsAndStatus")
	}
	var got []string
	for _, token := range tokens {
		switch token {
		case "requestScopedEvidence", "examine", "examineScopedSources", "reportBlocked", "askEngineerForInformation", "returnEvidenceToAgent", "draftWithExplicitGaps", "draftSupportedModel", "submitExactDraft", "checkSubmittedContents", "returnValidationToAgent", "presentDraftEvidenceGapsAndStatus", "reviseFromCorrections":
			got = append(got, token)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s got %v want %v", c.Name, got, want)
	}
}

func TestUC14Workflow(t *testing.T) {
	var want struct {
		Pins  map[string]bool
		Steps []examination
	}
	if err := json.Unmarshal([]byte(solver.Read(t, examinationData+"workflow.json")), &want); err != nil || len(want.Steps) != 7 {
		t.Fatalf("invalid workflow expectations: %v", err)
	}
	r, code := solver.RunInputs(t, solver.Read(t, examinationData+"workflow.sysml"), []string{"-trace", "-action", "UC14Trace::exercise"}, append(examinationInputs, examinationWorkflow))
	c := solver.RequireChecks(t, r, code, 1)[0]
	pins := solver.Pins(c)
	for k, v := range want.Pins {
		if pins[k] != fmt.Sprint(v) {
			t.Errorf("%s got %q want %v", k, pins[k], v)
		}
	}
	var tokens []string
	for _, line := range c.Lines {
		if m := solver.Token.FindStringSubmatch(line); m != nil {
			tokens = append(tokens, m[1])
		}
	}
	for i, step := range want.Steps {
		start, end := slices.Index(tokens, fmt.Sprintf("call%d", i)), slices.Index(tokens, fmt.Sprintf("inspect%d", i))
		if start < 0 || end <= start {
			t.Fatalf("missing call or inspection %d", i)
		}
		step.Name = fmt.Sprintf("call%d", i)
		step.verifyRoute(t, tokens[start+1:end])
	}
}

func TestUC14Lifecycle(t *testing.T) {
	var cases []examination
	if err := json.Unmarshal([]byte(solver.Read(t, examinationData+"lifecycle.json")), &cases); err != nil || len(cases) != 7 {
		t.Fatalf("invalid lifecycle expectations: %v", err)
	}
	inputs := append(examinationInputs, "../../model/requirements/UC14_requirements.sysml", "../../model/verification/UC14_verification.sysml", examinationWorkflow, "../../model/behaviour/state_machines/UC14_lifecycle.sysml")
	flags := []string{"-trace", "-schedule", "declared", "-instantiate", "TraceUC14::receiver", "-action", "TraceUC14::exercise", "-advance", "2"}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			r, code := solver.RunInputs(t, solver.Read(t, examinationData+c.Name+".sysml"), flags, inputs)
			result := solver.RequireChecks(t, r, code, 1)[0]
			trace := strings.Join(result.Lines, "\n")
			var moves, tokens []string
			for _, line := range result.Lines {
				if m := regexp.MustCompile(`^\[trace\] transition: (\w+ -> \w+)`).FindStringSubmatch(line); m != nil {
					moves = append(moves, m[1])
				}
			}
			for _, m := range solver.Token.FindAllStringSubmatch(trace, -1) {
				tokens = append(tokens, m[1])
			}
			c.verifyRoute(t, tokens)
			if !slices.Equal(moves, []string{"ready -> running", "running -> " + c.Terminal}) {
				t.Errorf("moves %v", moves)
			}
			_, rest, ok := strings.Cut(trace, "materialize: CompletedRun")
			leave := strings.Index(rest, "leave action node: state behavior execute")
			finish := strings.Index(trace, "transition: running -> "+c.Terminal+" (event: change)")
			if !ok || leave < 0 || len(trace)-len(rest)+leave >= finish {
				t.Error("missing or late completion capture")
			}
			ignored := 0
			if c.Redispatch {
				ignored = 1
			}
			if strings.Contains(trace, "choice step") || strings.Count(trace, "ModellingInvocation was consumed by no transition") != ignored {
				t.Error("ambiguous choice or unexpected redispatch")
			}
			pins := solver.Pins(result)
			for _, pin := range c.Pins {
				if pins[pin] != "true" {
					t.Errorf("%s got %q", pin, pins[pin])
				}
			}
		})
	}
}
