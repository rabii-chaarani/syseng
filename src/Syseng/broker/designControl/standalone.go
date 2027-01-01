package designcontrol

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"slices"
	"strings"
)

type Standalone struct {
	Project   string
	Selection func(context.Context, string) (api.ApprovalSettings, error)
	Read      func(context.Context, string) ([]st.Revision, error)
	Save      func(context.Context, string, api.UC01CapturedNeeds, string, st.Revision) error
	Validate  func(context.Context, []bc.SourceFile) ([]string, error)
	Review    func(context.Context, string, string, string, string, []bc.SourceFile) (string, error)
}

var standaloneStages = st.Stages()
var errStandalone = errors.New("standalone design unavailable")

func designDigest(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func statusReply(id string, head st.Revision, next string) api.DesignReply {
	status := &api.StandaloneDesignStatus{DesignId: id, Revision: head.ID, StageName: head.Stage, Fingerprint: head.Fingerprint, Status: head.Status, NextStage: next, Findings: slices.Clone(head.Findings)}
	r := api.DesignReply{Outcome: api.UC01OutcomeQuestion, Standalone: status}
	switch head.Status {
	case "":
		status.Status = "ready"
		r.Reason = "Submit the Needs draft with baseRevision new and the same complete interview."
	case "validating":
		r.Reason = "Validation has not settled. Revalidate the same files with baseRevision validate:" + head.ID
	case "pending":
		r.Reason = "Awaiting engineer review. To request a fresh offer, resubmit the same files with baseRevision review:" + head.ID
	case "failed":
		r.Outcome = api.UC01OutcomeFailed
		r.Reason = "Correct the reported validation findings before review."
	case "withheld":
		r.Reason = "Approval withheld. Revise this stage using the current revision."
	case "approved":
		r.Outcome = api.UC01OutcomeAccepted
		verb := "Engineer approved "
		if head.Reviewer == "automatic" {
			verb = "Automatically accepted "
		}
		r.Reason = verb + head.Stage + ". Next stage: " + next + "."
		if next == "Final validation" {
			r.Reason += " Protected scenario agreement is outstanding."
		}
	}
	return r
}

func rejectDraft(reason string) api.DesignReply {
	return api.DesignReply{Outcome: api.UC01OutcomeRejected, Reason: reason}
}

func (s Standalone) Submit(ctx context.Context, call api.DesignCall) (api.DesignReply, error) {
	if ctx == nil || s.Project == "" || s.Read == nil || ctx.Err() != nil {
		return api.DesignReply{}, errStandalone
	}
	opening := call
	opening.Draft = nil
	staged, trace, e := GuidedOpeningDesign(ctx, bc.WorkflowDispatch{InvocationId: rand.Text(), Request: opening})
	if e != nil {
		return api.DesignReply{}, e
	}
	if trace.Captured == nil {
		if call.Draft != nil {
			return rejectDraft("Complete the Needs interview before submitting a draft."), nil
		}
		reply, ok := staged.Reply.(api.DesignReply)
		if !ok {
			return api.DesignReply{}, errStandalone
		}
		return reply, nil
	}
	id := designDigest([]any{s.Project, trace.Captured})
	rows, e := s.Read(ctx, id)
	if e != nil {
		return api.DesignReply{}, e
	}
	return s.submitDraft(ctx, id, *trace.Captured, rows, call)
}

func draftBase(revision string) string {
	if revision == "" {
		return "new"
	}
	return revision
}

func (s Standalone) submitDraft(ctx context.Context, id string, needs api.UC01CapturedNeeds, rows []st.Revision, call api.DesignCall) (api.DesignReply, error) {
	var head st.Revision
	if len(rows) > 0 {
		head = rows[len(rows)-1]
		if rows[0].PolicyRevision == "" {
			s.Selection = nil
		}
	}
	var policy string
	if s.Selection != nil {
		settings, err := s.Selection(ctx, id)
		if err != nil || !validWorkspaceSettings(settings) {
			return api.DesignReply{}, errStandalone
		}
		policy = settings.PolicyRevision
	} else if head.PolicyRevision != "" {
		return api.DesignReply{}, errStandalone
	}
	stages := st.StagesFor(st.Revision{PolicyRevision: policy})
	inputs, approved, ok := standalonePrefix(id, rows, stages)
	if !ok {
		return api.DesignReply{}, errStandalone
	}
	next := stages[len(inputs)]
	d := call.Draft
	if d == nil {
		return statusReply(id, head, next), nil
	}
	if s.Save == nil || s.Validate == nil || s.Review == nil || len(d.Files) == 0 {
		return api.DesignReply{}, errStandalone
	}
	files := slices.Clone([]bc.SourceFile(d.Files))
	exact := d.StageName == head.Stage && slices.Equal(files, head.Files)
	// Only the first three grouped pilot stages can rotate a pending offer in place.
	earlyPilot := len(inputs) < 3 && policy == ""
	reoffer := strings.HasPrefix(d.BaseRevision, "review:")
	if reoffer {
		if !exact || head.Status != "pending" || d.BaseRevision != "review:"+head.ID {
			return rejectDraft("That review is no longer current."), nil
		}
		if earlyPilot {
			head.Offer = rand.Text()
			if err := s.Save(ctx, id, needs, head.ID, head); err != nil {
				return api.DesignReply{}, err
			}
			return s.review(ctx, id, needs, head, len(inputs))
		}
	}
	base := draftBase(head.ID)
	prior := draftBase(head.Parent)
	if exact && (d.BaseRevision == prior || d.BaseRevision == base) {
		return statusReply(id, head, next), nil
	}
	retry := reoffer || (exact && head.Status == "validating" && d.BaseRevision == "validate:"+head.ID)
	if next == "Final validation" {
		return rejectDraft("Final validation requires a separate final review."), nil
	}
	if (!retry && d.BaseRevision != base) || d.StageName != next {
		return rejectDraft("Read the current design status before submitting this stage."), nil
	}
	for _, f := range files {
		if containsSourcePath(approved, f.Path) {
			return rejectDraft("A proposed path belongs to an approved stage."), nil
		}
	}
	rev := st.Revision{PolicyRevision: policy, ID: rand.Text(), Parent: head.ID, Stage: next, Status: "validating", Files: files, Inputs: inputs,
		Fingerprint: designDigest([]any{id, next, inputs, files})}
	expected := head.ID
	if !earlyPilot && retry {
		expected = d.BaseRevision
	}
	if err := s.Save(ctx, id, needs, expected, rev); err != nil {
		return api.DesignReply{}, err
	}
	findings, err := s.Validate(ctx, append(approved, files...))
	if err != nil {
		return api.DesignReply{}, err
	}
	if len(findings) == 0 {
		rev.Status = "pending"
		rev.Offer = rand.Text()
	} else {
		rev.Status = "failed"
		rev.Findings = findings
	}
	if err = s.Save(ctx, id, needs, rev.ID, rev); err != nil {
		return api.DesignReply{}, err
	}
	if rev.Status == "failed" {
		return statusReply(id, rev, next), nil
	}
	return s.review(ctx, id, needs, rev, len(inputs))
}

func (s Standalone) review(ctx context.Context, id string, needs api.UC01CapturedNeeds, r st.Revision, index int) (api.DesignReply, error) {
	rows, err := s.Read(ctx, id)
	if err != nil || len(rows) == 0 {
		return api.DesignReply{}, errStandalone
	}
	current := rows[len(rows)-1]
	if current.PolicyRevision != r.PolicyRevision || current.Stage != r.Stage ||
		len(current.Findings) > 0 || !slices.Equal(current.Inputs, r.Inputs) ||
		current.ID != r.ID || current.Offer != r.Offer || current.Status != "pending" ||
		current.Fingerprint != r.Fingerprint || !slices.Equal(current.Files, r.Files) {
		return rejectDraft("The offer is no longer current. Check the latest status."), nil
	}
	route, err := s.route(ctx, id, r)
	if err != nil {
		return api.DesignReply{}, err
	}
	choice := "approved"
	r.Reviewer = "automatic"
	if route == api.DecisionRouteHumanReview {
		choice, err = s.Review(ctx, s.Project, r.Stage, r.ID, r.Fingerprint, slices.Clone(r.Files))
		if err != nil || ctx.Err() != nil {
			return api.DesignReply{}, errStandalone
		}
		r.Reviewer = "local-engineer"
	}
	if choice == "" {
		return statusReply(id, r, r.Stage), nil
	}
	if choice != "approved" && choice != "withheld" {
		return api.DesignReply{}, errStandalone
	}
	r.Status = choice
	if again, err := s.route(ctx, id, r); err != nil || again != route {
		return api.DesignReply{}, errStandalone
	}
	stages := st.StagesFor(r)
	if choice == "approved" && index == len(stages)-2 {
		rows = slices.Clone(rows)
		rows[len(rows)-1] = r
		if !verifiedStandaloneHistory(id, rows) {
			return api.DesignReply{}, errStandalone
		}
	}
	if err = s.Save(ctx, id, needs, r.ID, r); err != nil {
		return api.DesignReply{}, err
	}
	if choice == "approved" {
		index++
	}
	return statusReply(id, r, stages[index]), nil
}

func (s Standalone) route(ctx context.Context, id string, r st.Revision) (api.DecisionRoute, error) {
	if s.Selection == nil {
		if r.PolicyRevision == "" {
			return api.DecisionRouteHumanReview, nil
		}
		return api.DecisionRouteBlocked, errStandalone
	}
	current, err := s.Selection(ctx, id)
	if err != nil {
		return api.DecisionRouteBlocked, err
	}
	current.AvailablePoints = WorkspacePoints()
	route := RouteDecision(current, WorkspaceCheck{Point: r.Stage, PolicyRevision: r.PolicyRevision, WithinScope: ctx.Err() == nil, Outcome: api.UC01OutcomeAccepted})
	if route == api.DecisionRouteBlocked {
		return route, errStandalone
	}
	return route, nil
}

func containsSourcePath(files []bc.SourceFile, path string) bool {
	return slices.ContainsFunc(files, func(f bc.SourceFile) bool { return strings.EqualFold(f.Path, path) })
}

func verifiedStandaloneHistory(id string, rows []st.Revision) bool {
	if len(rows) == 0 {
		return false
	}
	stages := st.StagesFor(rows[0])
	inputs, _, ok := standalonePrefix(id, rows, stages)
	return ok && len(inputs) == len(stages)-1
}

// Records checks scope and parent links. Rebuild the exact ordered inputs and
// source bytes once, preserving the nil first input used in fingerprints.
func standalonePrefix(id string, rows []st.Revision, stages []string) (inputs []string, files []bc.SourceFile, ok bool) {
	offers := make(map[string]bool)
	valid := true
	workspace := len(rows) > 0 && rows[0].PolicyRevision != ""
	for _, r := range rows {
		if r.Status != "approved" {
			continue
		}
		if len(inputs) >= len(stages)-1 {
			return nil, nil, false
		}
		automatic := r.Reviewer == "automatic" && r.PolicyRevision != ""
		valid = valid && r.Stage == stages[len(inputs)] && (r.PolicyRevision != "") == workspace &&
			(r.Reviewer == "local-engineer" || automatic) && r.Offer != "" && !offers[r.Offer] &&
			slices.Equal(r.Inputs, inputs) && r.Fingerprint == designDigest([]any{id, r.Stage, inputs, r.Files})
		for _, file := range r.Files {
			valid = valid && !containsSourcePath(files, file.Path)
			files = append(files, file)
		}
		offers[r.Offer] = true
		inputs = append(inputs, r.ID)
	}
	// The grouped pilot defers the prefix audit until final validation.
	if len(inputs) == len(stages)-1 {
		return inputs, files, valid && rows[len(rows)-1].Status == "approved"
	}
	return inputs, files, valid || !workspace
}
