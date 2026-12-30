package designcontrol

import (
	"context"
	"encoding/json"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"strings"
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
	var stage3Validated []bc.SourceFile
	var stage3ReviewStage, stage3ReviewRevision, stage3ReviewFingerprint string
	var stage3ReviewFiles []bc.SourceFile
	s := Standalone{
		Project: "pilot",
		Read:    func(context.Context, string) ([]st.Revision, error) { return append([]st.Revision(nil), rows...), nil },
		Save: func(_ context.Context, _ string, _ api.UC01CapturedNeeds, expected string, r st.Revision) error {
			if len(rows) > 0 && rows[len(rows)-1].ID != strings.TrimPrefix(strings.TrimPrefix(expected, "review:"), "validate:") {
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
			if len(files) > 0 && files[len(files)-1].Path == "Requirements.sysml" {
				stage3Validated = append([]bc.SourceFile(nil), files...)
			}
			if files[len(files)-1].Contents == "package Bad {}" {
				return []string{"invalid"}, nil
			}
			return nil, nil
		},
		Review: func(_ context.Context, _ string, stage, revision, fingerprint string, files []bc.SourceFile) (string, error) {
			votes++
			if stage == standaloneStages[2] {
				stage3ReviewStage, stage3ReviewRevision, stage3ReviewFingerprint = stage, revision, fingerprint
				stage3ReviewFiles = append([]bc.SourceFile(nil), files...)
			}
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
	request.Draft.Files[0] = bc.SourceFile{Path: "Requirements.sysml", Contents: "package Bad {}"}
	stage2Votes := votes
	run("failed")
	failedDraft := request.Draft
	request.Draft = nil
	failedStatus, e := s.Submit(t.Context(), request)
	request.Draft = failedDraft
	if e != nil || failedStatus.Standalone == nil || len(failedStatus.Standalone.Findings) != 1 ||
		failedStatus.Standalone.Findings[0] != "invalid" || votes != stage2Votes || len(rows) != 5 {
		t.Fatal("invalid requirements draft was offered")
	}

	request.Draft.BaseRevision = rows[4].ID
	request.Draft.Files[0].Contents = "package Requirements {}"
	decision = ""
	run("pending")
	if votes != stage2Votes+1 || len(rows) != 6 || len(stage3Validated) != 3 ||
		stage3Validated[0].Path != "Needs.sysml" || stage3Validated[1].Path != "UseCases.sysml" ||
		stage3Validated[2].Path != "Requirements.sysml" {
		t.Fatal("requirements validation omitted approved inputs")
	}

	review := "review:" + rows[5].ID
	offer := rows[5].Offer
	request.Draft.BaseRevision = "review:stale"
	if r, e := s.Submit(t.Context(), request); e != nil || r.Outcome != api.UC01OutcomeRejected || votes != stage2Votes+1 || rows[5].Offer != offer {
		t.Fatal("stale requirements review changed state")
	}

	decision = "withheld"
	request.Draft.BaseRevision = review
	run("withheld")
	if votes != stage2Votes+2 {
		t.Fatal("withheld requirements decision advanced")
	}
	request.Draft.BaseRevision = rows[5].ID
	request.Draft.Files[0].Contents = "package CorrectedRequirements {}"
	decision = "approved"
	run("approved")
	if votes != stage2Votes+3 || len(rows) != 7 {
		t.Fatal("corrected requirements draft was not approved")
	}
	stage3 := rows[6]
	if len(stage3.Inputs) != 2 || stage3.Inputs[0] != rows[2].ID || stage3.Inputs[1] != rows[3].ID ||
		stage3ReviewStage != stage3.Stage || stage3ReviewRevision != stage3.ID ||
		stage3ReviewFingerprint != stage3.Fingerprint || len(stage3ReviewFiles) != 1 ||
		stage3ReviewFiles[0] != stage3.Files[0] {
		t.Fatal("requirements approval was not bound to its exact draft and approved inputs")
	}

	request.Draft.StageName = standaloneStages[3]
	request.Draft.BaseRevision = stage3.ID
	request.Draft.Files[0] = bc.SourceFile{Path: "Behaviour.sysml", Contents: "package Behaviour {}"}
	afterStage3 := request.Draft
	request.Draft = nil
	status, e := s.Submit(t.Context(), request)
	if e != nil || status.Standalone == nil || status.Standalone.NextStage != standaloneStages[3] {
		t.Fatalf("approved model sequence not reported after requirements: %+v %v", status, e)
	}
	request.Draft = afterStage3
	decision = ""
	check := s.Validate
	s.Validate = func(context.Context, []bc.SourceFile) ([]string, error) { return nil, errors.New("interrupted") }
	if _, err := s.Submit(t.Context(), request); err == nil {
		t.Fatal("lost worker interruption")
	}
	interrupted := rows[len(rows)-1]
	s.Validate = check
	request.Draft.BaseRevision = "validate:" + interrupted.ID
	run("pending")
	pending := rows[len(rows)-1]
	if interrupted.Status != "validating" || pending.ID == interrupted.ID || pending.Parent != interrupted.ID || pending.Fingerprint != interrupted.Fingerprint || votes != stage2Votes+4 {
		t.Fatal("later recovery lost the interrupted draft or repeated review")
	}
	request.Draft.BaseRevision = "review:" + pending.ID
	s.Validate = func(_ context.Context, files []bc.SourceFile) ([]string, error) {
		if len(files) != 4 || files[2] != stage3.Files[0] || files[3] != pending.Files[0] {
			t.Fatal("recheck omitted approved inputs or changed draft")
		}
		return []string{"requiredApis: ComponentA"}, nil
	}
	before := votes
	run("failed")
	failed := rows[len(rows)-1]
	if votes != before || failed.ID == pending.ID || failed.Parent != pending.ID || failed.Fingerprint != pending.Fingerprint || len(failed.Findings) != 1 {
		t.Fatal("failed recheck left the old offer current or lost the finding")
	}
	s.Validate = check
	if r, err := s.Submit(t.Context(), request); err != nil || r.Outcome != api.UC01OutcomeRejected || votes != before {
		t.Fatal("stale offer was replayed")
	}
	request.Draft.BaseRevision = failed.ID
	request.Draft.Files[0].Contents = "package Revised {}"
	run("pending")
	decision = "approved"
	request.Draft.BaseRevision = "review:" + rows[len(rows)-1].ID
	run("approved")
	request.Draft.StageName = standaloneStages[4]
	request.Draft.BaseRevision = rows[len(rows)-1].ID
	request.Draft.Files[0] = bc.SourceFile{Path: "Verification.sysml", Contents: "package Verification {}"}
	run("approved")
	testFinalReadback(t, s, request, rows, status.Standalone.DesignId)
	statusRequest := request
	statusRequest.Draft = nil
	priorVotes := votes
	reply, err := s.Submit(t.Context(), statusRequest)
	if err != nil || reply.Standalone == nil || reply.Standalone.NextStage != "Final validation" ||
		reply.Outcome == api.UC01OutcomeComplete || votes != priorVotes || !strings.Contains(reply.Reason, "scenario agreement") {
		t.Fatalf("expected outstanding scenario agreement without a vote: %+v %v", reply, err)
	}
	request.Draft.StageName = "Final validation"
	request.Draft.BaseRevision = rows[len(rows)-1].ID
	request.Draft.Files[0] = bc.SourceFile{Path: "Final.sysml", Contents: "package Final {}"}
	before = votes
	if r, err := s.Submit(t.Context(), request); err != nil || r.Outcome != api.UC01OutcomeRejected || votes != before {
		t.Fatal("ordinary draft reached final review")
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
	if current.Parent != rows[1].ID || current.ID == rows[1].ID || current.Fingerprint != rows[1].Fingerprint {
		t.Fatal("validation recovery lost draft identity or interrupted history")
	}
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

func testFinalReadback(t *testing.T, s Standalone, request api.DesignCall, rows []st.Revision, id string) {
	t.Helper()
	s.Save = func(context.Context, string, api.UC01CapturedNeeds, string, st.Revision) error {
		t.Fatal("readback attempted to save")
		return nil
	}
	s.Review = func(context.Context, string, string, string, string, []bc.SourceFile) (string, error) {
		t.Fatal("readback attempted to review")
		return "", nil
	}
	pending := append([]st.Revision(nil), rows...)
	last := &pending[len(pending)-1]
	last.Status, last.Reviewer = "pending", ""
	pending[2].Reviewer = "agent"
	check := s
	check.Read = func(context.Context, string) ([]st.Revision, error) { return pending, nil }
	check.Review = func(context.Context, string, string, string, string, []bc.SourceFile) (string, error) {
		return "approved", nil
	}
	if _, err := check.review(t.Context(), id, api.UC01CapturedNeeds{}, *last, 4); err == nil || last.Status != "pending" {
		t.Fatal("invalid prerequisites allowed the last approval to settle")
	}
	for _, request := range []api.DesignCall{request, {ProblemInput: request.ProblemInput, NeedsInput: request.NeedsInput}} {
		r, err := s.Submit(t.Context(), request)
		if err != nil || r.Standalone == nil || r.Standalone.NextStage != "Final validation" || r.Outcome != api.UC01OutcomeAccepted {
			t.Fatalf("missing final prerequisite status: %+v %v", r, err)
		}
		for name, alter := range map[string]func([]st.Revision){
			"bytes":            func(h []st.Revision) { h[2].Files = []bc.SourceFile{{Path: "Needs.sysml", Contents: "changed"}} },
			"duplicate offer":  func(h []st.Revision) { h[3].Offer = h[2].Offer },
			"unbound reviewer": func(h []st.Revision) { h[2].Reviewer = "agent" },
			"wrong order":      func(h []st.Revision) { h[2], h[3] = h[3], h[2] },
			"foreign design": func(h []st.Revision) {
				h[2].Fingerprint = designDigest([]any{"other", h[2].Stage, h[2].Inputs, h[2].Files})
			},
		} {
			h := append([]st.Revision(nil), rows...)
			alter(h)
			bad := s
			bad.Read = func(context.Context, string) ([]st.Revision, error) { return h, nil }
			if result, err := bad.Submit(t.Context(), request); err == nil || result.Standalone != nil {
				t.Errorf("%s reached final validation", name)
			}
		}
	}
}
