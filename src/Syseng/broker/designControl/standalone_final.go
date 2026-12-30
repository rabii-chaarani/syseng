package designcontrol

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"maps"
	"slices"
)

// StandaloneFinal receives only enrolled inputs and protected broker callbacks.
type StandaloneFinal struct {
	Reviewer      api.AuthenticatedCaller
	Qualification st.Qualification
	History       []st.Revision
	Current       st.Checkpoint
	Check         func(context.Context, []bc.SourceFile, bool) ([]map[string]string, error)
	Prompt        func(context.Context, string, string, string, string, []bc.SourceFile) (string, error)
	Save          func(st.Checkpoint, st.Checkpoint) error
}

func (f *StandaloneFinal) advance(next st.Checkpoint) error {
	next.Parent, next.Key = f.Current.Key, rand.Text()
	if err := f.Save(f.Current, next); err != nil {
		return err
	}
	f.Current = next
	return nil
}

func (f *StandaloneFinal) assembly() (designwork.Head, owner.UC01Assembly, []bc.SourceFile, error) {
	q := f.Qualification
	var h designwork.Head
	var a owner.UC01Assembly
	if !verifiedStandaloneHistory(q.Design, f.History) || !identified(q.Design, q.Fingerprint, q.Revision) || len(q.Scenarios) == 0 {
		return h, a, nil, errStandalone
	}
	last := f.History[len(f.History)-1]
	if last.ID != q.Revision || last.Fingerprint != q.Fingerprint {
		return h, a, nil, errStandalone
	}
	h.Version = last.ID
	h.Read.Schedule = &bc.UC01DraftStageSchedule{EffectiveOrder: st.Stages(), FinalStage: "Final validation"}
	a.CandidateId = q.Design
	a.Revision = api.UC01RevisionBinding{StageName: "Final validation", RevisionKey: last.ID, Fingerprint: last.Fingerprint}
	var inputs []api.UC01RevisionBinding
	var files []bc.SourceFile
	for _, r := range f.History {
		if r.Status != "approved" {
			continue
		}
		rev := api.UC01RevisionBinding{StageName: r.Stage, RevisionKey: r.ID, Fingerprint: r.Fingerprint}
		draft := api.UC01Draft{DraftId: r.ID, Revision: rev, Inputs: slices.Clone(inputs), InputsObserved: true}
		for _, file := range r.Files {
			if len(files) >= len(q.Files) {
				return h, a, nil, errStandalone
			}
			artifact := q.Files[len(files)]
			if file.Path != artifact.Path || fmt.Sprintf("%x", sha256.Sum256([]byte(file.Contents))) != artifact.SHA256 || len(artifact.Parts) == 0 {
				return h, a, nil, errStandalone
			}
			for _, part := range artifact.Parts {
				slice := api.UC01ArtifactSlice{SliceId: file.Path + "#" + string(part), ModelPart: part}
				draft.Slices = append(draft.Slices, slice)
				a.Manifest = append(a.Manifest, owner.UC01AssemblySlice{Slice: slice, SourceRevision: rev})
			}
			files = append(files, file)
		}
		inputs = append(inputs, rev)
		h.Ledger.Working = append(h.Ledger.Working, draft)
		h.Ledger.Approved = append(h.Ledger.Approved, bc.UC01ApprovedDraft{ReviewedOffer: api.UC01ApprovalOffer{Draft: draft, OfferId: r.Offer}})
		h.Ledger.AttemptIds = append(h.Ledger.AttemptIds, r.Offer)
	}
	if len(files) != len(q.Files) {
		return h, a, nil, errStandalone
	}
	seen := map[string]bool{}
	for _, s := range q.Scenarios {
		id := s.Name + "/" + s.Schedule
		if !identified(s.Name, s.Inputs) || s.Inputs != files[len(files)-1].Contents || len(s.Expected) == 0 || seen[id] || (s.Schedule != "declared" && s.Schedule != "reverse") {
			return h, a, nil, errStandalone
		}
		seen[id] = true
	}
	return h, a, files, nil
}

// Review is entered only by the protected engineer session. A recovered offer
// reuses its observations, never the authorization for another execution.
func (f *StandaloneFinal) Review(ctx context.Context) (string, error) {
	q := f.Qualification
	if f.Reviewer.Role != api.CallerRoleEngineer || !identified(f.Reviewer.PrincipalId, f.Reviewer.ProjectId) || f.Prompt == nil || f.Check == nil || f.Save == nil {
		return "", errStandalone
	}
	h, a, files, err := f.assembly()
	if err != nil {
		return "", err
	}
	digest := designDigest(q)
	c := f.Current
	if c.Key != "" && (c.Reviewer != f.Reviewer || c.Assembly != q.Fingerprint) {
		return "", errStandalone
	}
	if c.Phase == "complete" {
		if c.Qualification != digest || !completedStandalone(c, q.Design, q.Revision) {
			return "", errStandalone
		}
		return "complete", nil
	}
	if _, err = f.Check(ctx, files, false); err != nil {
		return "", err
	}
	if c.Qualification != digest || c.Phase != "presented" && c.Phase != "agreed" {
		terms, err := json.MarshalIndent(q.Scenarios, "", "  ")
		if err != nil {
			return "", err
		}
		choice, err := f.Prompt(ctx, f.Reviewer.ProjectId, "Standalone scenario agreement", q.Revision, q.Fingerprint, append([]bc.SourceFile{{Path: "Scenario selection and independent expectations", Contents: string(terms)}}, files...))
		if err != nil || ctx.Err() != nil {
			return "", errStandalone
		}
		if choice == "" {
			return "outstanding", nil
		}
		next := st.Checkpoint{Assembly: q.Fingerprint, Qualification: digest, Reviewer: f.Reviewer, Phase: "declined"}
		if choice == "approved" {
			next.Phase = "agreed"
		} else if choice != "withheld" {
			return "", errStandalone
		}
		if err = f.advance(next); err != nil {
			return "", err
		}
		if choice == "withheld" {
			return "declined", nil
		}
	}
	if f.Current.Phase == "agreed" {
		next := f.Current
		next.Phase, next.Attempt = "running", rand.Text()
		if err = f.advance(next); err != nil {
			return "", err
		}
	}
	return f.final(ctx, h, a, files)
}

func (f *StandaloneFinal) final(ctx context.Context, h designwork.Head, a owner.UC01Assembly, files []bc.SourceFile) (string, error) {
	c := f.Current
	if !identified(c.Attempt) {
		return "", errStandalone
	}
	seq := int64(len(f.History) + 1)
	plan := owner.UC01FinalValidationPlan{Assembled: a}
	plan.Validation = bc.UC01ValidationAttempt{AttemptId: c.Attempt, Sequence: seq, Checked: a.Revision, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules, bc.UC01CheckKindComponentCycles, bc.UC01CheckKindRequiredApis}, Disposition: bc.UC01ValidationStatePassed, Completed: &bc.DraftValidationEvent{Sequence: seq, DraftFingerprint: a.Revision.Fingerprint, ChecksPassed: true}}
	plan.TraceEvidence = &owner.UC01FinalTraceEvidence{Checked: a.Revision, AttemptId: c.Attempt, Sequence: seq, NeedsTraceable: true, VerificationExpected: true}
	for _, s := range f.Qualification.Scenarios {
		plan.AgreedIds = append(plan.AgreedIds, s.Name+"/"+s.Schedule)
	}
	observe := func(_ context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		i := slices.Index(plan.AgreedIds, id)
		if i < 0 || r != a.Revision || len(c.Outcomes) != len(plan.AgreedIds) {
			return owner.UC01AgreedScenario{}, errStandalone
		}
		s := f.Qualification.Scenarios[i]
		return owner.UC01AgreedScenario{ScenarioId: id, Request: api.SimulationRequest{ScenarioName: s.Name}, ObservedRevision: r, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: maps.Equal(c.Outcomes[i], s.Expected)}, nil
	}
	providers := FinalProviders{Inspect: func(context.Context, []bc.UC01WorkingDraftSource) (owner.UC01FinalValidationPlan, error) {
		return plan, nil
	}, Observe: observe}
	providers.Run = func(ctx context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		if c.Phase != "running" {
			return owner.UC01AgreedScenario{}, errStandalone
		}
		if c.Outcomes == nil {
			var e error
			c.Outcomes, e = f.Check(ctx, files, true)
			if e != nil {
				return owner.UC01AgreedScenario{}, e
			}
		}
		return observe(ctx, r, id)
	}
	var state finalPresentation
	if c.Phase == "running" {
		var err error
		state, err = prepareFinal(ctx, h, f.Reviewer, providers)
		if err != nil {
			return "", err
		}
		c.Phase = "presented"
		c.Presentation, err = json.Marshal(state)
		if err != nil {
			return "", err
		}
		if err = f.advance(c); err != nil {
			return "", err
		}
	} else if c.Phase != "presented" || json.Unmarshal(c.Presentation, &state) != nil || state.Version != h.Version || state.Reviewer != f.Reviewer || state.Decision != nil {
		return "", errStandalone
	}
	if _, ok := state.recheck(ctx, h, providers, nil); !ok {
		return "", errStandalone
	}
	evidence, err := json.MarshalIndent(state.Offer, "", "  ")
	if err != nil {
		return "", err
	}
	outcomes, _ := json.MarshalIndent(c.Outcomes, "", "  ")
	choice, err := f.Prompt(ctx, f.Reviewer.ProjectId, "Final validation", h.Version, a.Revision.Fingerprint, append([]bc.SourceFile{{Path: "Observed results", Contents: string(outcomes)}, {Path: "Final evidence", Contents: string(evidence)}}, files...))
	if err != nil || ctx.Err() != nil {
		return "", errStandalone
	}
	if choice == "" {
		return "presented", nil
	}
	decision := api.DecideReviewOffer{OfferId: c.Attempt, DraftId: a.CandidateId, Choice: owner.UC01DecisionWithhold}
	c.Phase = "withheld"
	if choice == "confirmed" {
		decision.Choice = owner.UC01DecisionApprove
		decision.FinalConfirmation = &api.UC01FinalConfirmation{ArchitectureReviewed: true, ExpectedBehaviourConfirmed: true, SimplicityConfirmed: true}
		c.Phase = "complete"
	} else if choice != "withheld" {
		return "", errStandalone
	}
	if !state.settle(ctx, h, providers, decision) {
		return "", errStandalone
	}
	c.Presentation, err = json.Marshal(state)
	if err != nil {
		return "", err
	}
	return c.Phase, f.advance(c)
}
