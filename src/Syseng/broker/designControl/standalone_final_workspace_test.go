package designcontrol

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func workspaceFinalFixture(t *testing.T, points []string) StandaloneFinal {
	t.Helper()
	f := finalSessionFixture(t)
	f.Settings = api.ApprovalSettings{PolicyRevision: "p1", AvailablePoints: WorkspacePoints(), Selection: api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: points}}
	q := &f.Qualification
	q.Files, f.History = nil, nil
	q.Queries, q.ExpectedTrace = []string{"architecture", "simplicity"}, "reviewed report"
	q.ArchitectureAssessment = &st.Assessment{Query: "architecture", Verdict: "pass"}
	q.SimplicityAssessment = &st.Assessment{Query: "simplicity", Verdict: "pass"}
	parts := []api.UC01ModelPart{api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartRequirements, api.UC01ModelPartVerificationCases, api.UC01ModelPartBehaviour, api.UC01ModelPartBehaviour, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartVerificationCases}
	var inputs []string
	for i, part := range parts {
		file := bc.SourceFile{Path: fmt.Sprintf("stage%d.sysml", i), Contents: "test"}
		r := st.Revision{ID: fmt.Sprintf("r%d", i), Stage: WorkspacePoints()[i], Status: "approved", PolicyRevision: "p1", Reviewer: "automatic", Offer: fmt.Sprintf("o%d", i), Files: []bc.SourceFile{file}, Inputs: inputs}
		r.Fingerprint = designDigest([]any{q.Design, r.Stage, inputs, r.Files})
		q.Files = append(q.Files, st.Artifact{Path: file.Path, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(file.Contents))), Parts: []api.UC01ModelPart{part}})
		inputs = append(inputs, r.ID)
		f.History = append(f.History, r)
		q.Revision, q.Fingerprint = r.ID, r.Fingerprint
	}
	f.Save = func(st.Checkpoint, st.Checkpoint) error { return nil }
	return f
}

func TestStandaloneFinalWorkspaceDecisions(t *testing.T) {
	for _, points := range [][]string{{}, {"Scenario agreement"}, {"Final validation"}, {"Scenario agreement", "Final validation"}} {
		t.Run(fmt.Sprint(points), func(t *testing.T) {
			f := workspaceFinalFixture(t, points)
			var votes []string
			var runs int
			f.Check = func(_ context.Context, files []bc.SourceFile, run bool) ([]map[string]string, error) {
				if len(files) != 11 {
					t.Fatal("missing assembly")
				}
				if run {
					runs++
				}
				return []map[string]string{{"result": "correct"}}, nil
			}
			phase, err := f.Review(t.Context())
			if err != nil || (len(points) == 0) != (phase == "complete") || slices.Contains(points, "Scenario agreement") && runs != 0 {
				t.Fatalf("unattended continuation: %v %v runs=%d", phase, err, runs)
			}
			f.Prompt = func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
				if stage == "Standalone scenario agreement" {
					votes = append(votes, "Scenario agreement")
					return "approved", nil
				}
				votes = append(votes, stage)
				return "confirmed", nil
			}
			phase, err = f.Review(t.Context())
			if err != nil || phase != "complete" || !slices.Equal(votes, points) || runs != 1 {
				t.Fatalf("phase=%v err=%v votes=%v runs=%d", phase, err, votes, runs)
			}
			if phase, err = f.Review(t.Context()); err != nil || phase != "complete" || runs != 1 || !slices.Equal(votes, points) {
				t.Fatalf("replayed final decision %v %v", phase, err)
			}
			var saved finalPresentation
			if json.Unmarshal(f.Current.Presentation, &saved) != nil || (saved.Decision != nil) != slices.Contains(points, "Final validation") {
				t.Fatal("incorrect human confirmation")
			}
			for point, origin := range map[string]api.DecisionRoute{"Scenario agreement": f.Current.ScenarioOrigin, "Final validation": f.Current.FinalOrigin} {
				want := api.DecisionRouteAutomatic
				if slices.Contains(points, point) {
					want = api.DecisionRouteHumanReview
				}
				if origin != want {
					t.Fatalf("%s origin %v", point, origin)
				}
			}
			f.Current.FinalOrigin = api.DecisionRouteBlocked
			if _, err := f.Review(t.Context()); err == nil {
				t.Fatal("wrong origin accepted")
			}
		})
	}
}

func TestStandaloneFinalAutomaticFailure(t *testing.T) {
	for _, problem := range []string{"empty policy", "empty terms", "no architecture", "failed simplicity", "unbound assessment", "failed check", "incomplete", "unexpected", "failed simulation", "cancelled"} {
		t.Run(problem, func(t *testing.T) {
			f := workspaceFinalFixture(t, []string{})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch problem {
			case "empty policy":
				f.Settings.PolicyRevision = ""
			case "no architecture":
				f.Qualification.ArchitectureAssessment = nil
			case "failed simplicity":
				f.Qualification.SimplicityAssessment.Verdict = "fail"
			case "unbound assessment":
				f.Qualification.SimplicityAssessment.Query = "other"
			case "empty terms":
				f.Qualification.Scenarios = nil
			}
			f.Check = func(_ context.Context, _ []bc.SourceFile, run bool) ([]map[string]string, error) {
				if problem == "failed check" || problem == "failed simulation" && run {
					return nil, context.Canceled
				}
				if !run {
					return nil, nil
				}
				switch problem {
				case "incomplete":
					return nil, nil
				case "unexpected":
					return []map[string]string{{"result": "wrong"}}, nil
				case "cancelled":
					cancel()
				default:
					t.Fatal("simulation without prerequisites")
				}
				return []map[string]string{{"result": "correct"}}, nil
			}
			if phase, err := f.Review(ctx); err == nil || phase == "complete" || f.Current.Phase == "complete" {
				t.Fatalf("invalid automatic completion: %v, %v", phase, err)
			}
		})
	}
}
