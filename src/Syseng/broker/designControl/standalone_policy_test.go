package designcontrol

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestStandaloneSelectionProgression(t *testing.T) {
	points := WorkspacePoints()[:11]
	for _, tc := range []struct {
		name      string
		selection api.ApprovalSelection
		reviews   []string
	}{
		{"human", api.ApprovalSelection{Preset: api.ReviewPresetHuman}, points},
		{"autonomous", api.ApprovalSelection{Preset: api.ReviewPresetAutonomous}, points[:2]},
		{"custom", api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: []string{"Model workflow state machine"}}, points[5:6]},
		{"empty", api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: []string{}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var request api.DesignCall
			if err := json.Unmarshal([]byte(`{"problemInput":{"text":"trace"},"needsInput":{"problemContext":"testing","affectedStakeholders":["dev"],"desiredOutcomes":["evidence"],"rationale":["trust"]},"draft":{"stageName":"Needs","baseRevision":"new","files":[{"path":"Needs.sysml","contents":"package Needs {}"}]}}`), &request); err != nil {
				t.Fatal(err)
			}
			var rows []st.Revision
			var reviews []string
			policy := "p1"
			invalid := true
			s := Standalone{Project: "pilot",
				Read: func(context.Context, string) ([]st.Revision, error) { return slices.Clone(rows), nil },
				Selection: func(context.Context, string) (api.ApprovalSettings, error) {
					return api.ApprovalSettings{PolicyRevision: policy, Selection: tc.selection}, nil
				},
				Save: func(_ context.Context, _ string, _ api.UC01CapturedNeeds, prior string, r st.Revision) error {
					if r.ID == prior {
						rows[len(rows)-1] = r
					} else {
						rows = append(rows, r)
					}
					return nil
				},
				Validate: func(context.Context, []bc.SourceFile) ([]string, error) {
					if invalid {
						return []string{"bad source"}, nil
					}
					return nil, nil
				},
				Review: func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
					reviews = append(reviews, stage)
					return "approved", nil
				},
			}
			first, err := s.Submit(t.Context(), request)
			if err != nil || first.Outcome != api.UC01OutcomeFailed || len(reviews) != 0 {
				t.Fatal("failed checks escaped", first, err)
			}
			invalid = false
			request.Draft.BaseRevision = first.Standalone.Revision
			for i, stage := range points {
				request.Draft.StageName = stage
				request.Draft.Files[0].Path = fmt.Sprintf("stage%d.sysml", i)
				reply, err := s.Submit(t.Context(), request)
				if err != nil || reply.Outcome != api.UC01OutcomeAccepted {
					t.Fatalf("%s: %+v %v", stage, reply, err)
				}
				head := rows[len(rows)-1]
				if head.PolicyRevision != "p1" || (head.Reviewer == "automatic") == slices.Contains(tc.reviews, stage) {
					t.Fatal("wrong decision", head)
				}
				request.Draft.BaseRevision = reply.Standalone.Revision
				if i == len(points)-1 && reply.Standalone.NextStage != "Final validation" {
					t.Fatal(reply)
				}
			}
			if !slices.Equal(reviews, tc.reviews) {
				t.Fatal(reviews)
			}
		})
	}
}
