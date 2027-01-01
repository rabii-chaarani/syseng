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
		r.Reason = "Engineer approved " + head.Stage + ". Next stage: " + next + "."
		if head.Reviewer == "automatic" {
			r.Reason = "Automatically accepted " + head.Stage + ". Next stage: " + next + "."
		}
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

func (s Standalone) submitDraft(ctx context.Context, id string, needs api.UC01CapturedNeeds, rows []st.Revision, call api.DesignCall) (api.DesignReply, error) {
	var head st.Revision
	var inputs []string
	var approved []bc.SourceFile
	for _, r := range rows {
		head = r
		if r.Status == "approved" {
			inputs = append(inputs, r.ID)
			approved = append(approved, r.Files...)
		}
	}
	var policy string
	if len(rows) > 0 && rows[0].PolicyRevision == "" {
		s.Selection = nil
	}
	if s.Selection != nil {
		settings, err := s.Selection(ctx, id)
		if err != nil || settings.PolicyRevision == "" || !st.ValidSelection(settings.Selection) {
			return api.DesignReply{}, errStandalone
		}
		policy = settings.PolicyRevision
	} else if head.PolicyRevision != "" {
		return api.DesignReply{}, errStandalone
	}
	stages := st.StagesFor(st.Revision{PolicyRevision: policy})
	if len(inputs) >= len(stages) {
		return api.DesignReply{}, errStandalone
	}
	next := stages[len(inputs)]
	if (policy != "" || next == "Final validation") && !verifiedStandalonePrefix(id, rows, stages, len(inputs)) {
		return api.DesignReply{}, errStandalone
	}
	d := call.Draft
	if d == nil {
		return statusReply(id, head, next), nil
	}
	if s.Save == nil || s.Validate == nil || s.Review == nil || len(d.Files) == 0 {
		return api.DesignReply{}, errStandalone
	}
	files := slices.Clone([]bc.SourceFile(d.Files))
	exact := d.StageName == head.Stage && slices.Equal(files, head.Files)
	reoffer := strings.HasPrefix(d.BaseRevision, "review:")
	if reoffer {
		if !exact || head.Status != "pending" || d.BaseRevision != "review:"+head.ID {
			return rejectDraft("That review is no longer current."), nil
		}
		if len(inputs) < 3 && policy == "" {
			head.Offer = rand.Text()
			if err := s.Save(ctx, id, needs, head.ID, head); err != nil {
				return api.DesignReply{}, err
			}
			return s.review(ctx, id, needs, head, len(inputs))
		}
	}
	base := head.ID
	if base == "" {
		base = "new"
	}
	prior := head.Parent
	if prior == "" {
		prior = "new"
	}
	if exact && (d.BaseRevision == prior || d.BaseRevision == base) {
		return statusReply(id, head, next), nil
	}
	recheck := exact && head.Status == "validating" && d.BaseRevision == "validate:"+head.ID
	if next == "Final validation" {
		return rejectDraft("Final validation requires a separate final review."), nil
	}
	if (!recheck && !reoffer && d.BaseRevision != base) || d.StageName != next {
		return rejectDraft("Read the current design status before submitting this stage."), nil
	}
	for _, f := range files {
		for _, saved := range approved {
			if strings.EqualFold(f.Path, saved.Path) {
				return rejectDraft("A proposed path belongs to an approved stage."), nil
			}
		}
	}
	rev := st.Revision{PolicyRevision: policy, ID: rand.Text(), Parent: head.ID, Stage: next, Status: "validating", Files: files, Inputs: inputs,
		Fingerprint: designDigest([]any{id, next, inputs, files})}
	expected := head.ID
	if (len(inputs) >= 3 || policy != "") && (recheck || reoffer) {
		expected = d.BaseRevision
	}
	if err := s.Save(ctx, id, needs, expected, rev); err != nil {
		return api.DesignReply{}, err
	}
	findings, err := s.Validate(ctx, append(approved, files...))
	if err != nil {
		return api.DesignReply{}, err
	}
	rev.Status = "pending"
	rev.Offer = rand.Text()
	if len(findings) > 0 {
		rev.Status = "failed"
		rev.Findings = findings
		rev.Offer = ""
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
	if s.Selection == nil && r.PolicyRevision == "" {
		return api.DecisionRouteHumanReview, nil
	}
	if s.Selection == nil {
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

// Records checks parent links and scope. Rebuild the approved prefix using the
// same nil first input and ordered source bytes as the original fingerprint.
func verifiedStandaloneHistory(id string, rows []st.Revision) bool {
	if len(rows) == 0 {
		return false
	}
	stages := st.StagesFor(rows[0])
	return verifiedStandalonePrefix(id, rows, stages, len(stages)-1)
}

func verifiedStandalonePrefix(id string, rows []st.Revision, stages []string, count int) bool {
	var inputs, paths []string
	offers := make(map[string]bool)
	for _, r := range rows {
		if r.Status != "approved" {
			continue
		}
		automatic := r.Reviewer == "automatic" && r.PolicyRevision != ""
		if len(inputs) >= len(stages)-1 || r.Stage != stages[len(inputs)] ||
			(r.PolicyRevision == "") != (rows[0].PolicyRevision == "") ||
			(r.Reviewer != "local-engineer" && !automatic) || r.Offer == "" || offers[r.Offer] ||
			!slices.Equal(r.Inputs, inputs) || r.Fingerprint != designDigest([]any{id, r.Stage, inputs, r.Files}) {
			return false
		}
		for _, file := range r.Files {
			if slices.ContainsFunc(paths, func(path string) bool { return strings.EqualFold(path, file.Path) }) {
				return false
			}
			paths = append(paths, file.Path)
		}
		offers[r.Offer] = true
		inputs = append(inputs, r.ID)
	}
	return len(inputs) == count && (count < len(stages)-1 || rows[len(rows)-1].Status == "approved")
}
