package designcontrol

import (
	"context"
	"encoding/json"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

func TestStandaloneRevisionFlow(t *testing.T) {
	var request api.DesignCall
	if err := json.Unmarshal([]byte(`{"problemInput":{"text":"trace"},"needsInput":{"problemContext":"testing","affectedStakeholders":["dev"],"desiredOutcomes":["evidence"],"rationale":["trust"]},"draft":{"stageName":"Needs","baseRevision":"new","files":[{"path":"Needs.sysml","contents":"package Bad {}"}]}}`), &request); err != nil {
		t.Fatal(err)
	}
	var rows []st.Revision
	votes := 0
	decision := ""
	s := Standalone{
		Project: "pilot",
		Read:    func(context.Context, string) ([]st.Revision, error) { return append([]st.Revision(nil), rows...), nil },
		Save: func(_ context.Context, _ string, _ api.UC01CapturedNeeds, expected string, r st.Revision) error {
			if len(rows) > 0 && rows[len(rows)-1].ID != expected {
				return errors.New("stale")
			}
			if r.ID == expected {
				rows[len(rows)-1] = r
			} else {
				rows = append(rows, r)
			}
			return nil
		},
		Validate: func(ctx context.Context, files []bc.SourceFile) ([]string, error) {
			if files[len(files)-1].Contents == "package Bad {}" {
				return []string{"invalid"}, nil
			}
			return nil, nil
		},
		Review: func(context.Context, string, string, string, string, []bc.SourceFile) (string, error) {
			votes++
			return decision, nil
		},
	}
	run := func(want string) {
		t.Helper()
		reply, e := s.Submit(t.Context(), request)
		if e != nil || reply.Standalone == nil || reply.Standalone.Status != want {
			t.Fatalf("want %s: %+v %v", want, reply, e)
		}
	}
	run("failed")
	original := request.Draft
	request.Draft = nil
	run("failed")
	request.Draft = original
	if votes != 0 || len(rows) != 1 {
		t.Fatal("invalid draft offered")
	}
	request.Draft.BaseRevision = rows[0].ID
	request.Draft.Files[0].Contents = "package Needs {}"
	run("pending")
	nonce := rows[1].Offer
	run("pending")
	if votes != 1 || len(rows) != 2 {
		t.Fatal("retry presented again")
	}
	request.Draft.BaseRevision = "review:" + rows[1].ID
	stale := request.Draft.BaseRevision
	request.Draft.BaseRevision = "review:stale"
	if r, e := s.Submit(t.Context(), request); e != nil || r.Outcome != api.UC01OutcomeRejected || votes != 1 || rows[1].Offer != nonce {
		t.Fatal("stale review changed state")
	}
	request.Draft.BaseRevision = stale
	decision = "withheld"
	run("withheld")
	if rows[1].Offer == nonce || votes != 2 {
		t.Fatal("offer reused")
	}
	request.Draft.BaseRevision = rows[1].ID
	request.Draft.Files[0].Contents = "package BetterNeeds {}"
	decision = "approved"
	run("approved")
	run("approved")
	draft := request.Draft
	request.Draft = nil
	run("approved")
	request.Draft = draft
	if votes != 3 || len(rows) != 3 {
		t.Fatal("status changed history")
	}
	request.Draft.StageName = "Use cases"
	request.Draft.BaseRevision = rows[2].ID
	request.Draft.Files[0].Path = "NEEDS.sysml"
	if r, e := s.Submit(t.Context(), request); e == nil && r.Outcome != api.UC01OutcomeRejected {
		t.Fatal("approved path overwritten")
	}
	if votes != 3 || len(rows) != 3 {
		t.Fatal("collision wrote a draft")
	}
	request.Draft.Files[0].Path = "UseCases.sysml"
	request.Draft.Files[0].Contents = "package Cases {}"
	run("approved")
	if len(rows) != 4 || len(rows[3].Inputs) != 1 || rows[3].Inputs[0] != rows[2].ID {
		t.Fatal("approved input missing")
	}
	oldApproved := rows[3]
	request.Draft.StageName = standaloneStages[2]
	request.Draft.BaseRevision = oldApproved.ID
	request.Draft.Files[0] = bc.SourceFile{Path: "Architecture.sysml", Contents: "package Architecture {}"}
	if r, e := s.Submit(t.Context(), request); e != nil || r.Outcome != api.UC01OutcomeRejected || len(rows) != 4 {
		t.Error("unqualified stage advanced")
	}
	rows = rows[:1]
	request.Draft.StageName = "Needs"
	request.Draft.BaseRevision = rows[0].ID
	request.Draft.Files[0] = bc.SourceFile{Path: "Needs.sysml", Contents: "package Corrected {}"}
	validate := s.Validate
	s.Validate = func(context.Context, []bc.SourceFile) ([]string, error) { return nil, errors.New("interrupted") }
	_, _ = s.Submit(t.Context(), request)
	if rows[1].Status != "validating" {
		t.Fatal("lost interrupted draft")
	}
	s.Validate = validate
	request.Draft.BaseRevision = "validate:" + rows[1].ID
	decision = ""
	run("pending")
	current := rows[len(rows)-1]
	request.Draft.BaseRevision = "review:" + current.ID
	oldSave := s.Save
	s.Save = func(ctx context.Context, id string, info api.UC01CapturedNeeds, expected string, r st.Revision) error {
		if e := oldSave(ctx, id, info, expected, r); e != nil {
			return e
		}
		rows[len(rows)-1].Offer = "other"
		return nil
	}
	oldCount := votes
	if r, e := s.Submit(t.Context(), request); e != nil || r.Outcome != api.UC01OutcomeRejected || votes != oldCount {
		t.Fatal("superseded offer presented")
	}
}
