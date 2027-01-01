package broker

import (
	"context"
	"crypto/rand"
	"errors"

	"slices"
	"strings"

	evidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (p EvidenceProviders) evidenceRequest(call api.AgentCall) (api.AgentCall, string, string) {
	switch r := contractValue(call).(type) {
	case api.SelectTests:
		r.ChangedPaths = slices.Clone(r.ChangedPaths)
		return r, "UC11", r.Repository.SnapshotKey
	case api.AssessChangeImpactWithEvidenceCall:
		return frozenImpactRequest(r), "UC12", r.Repository.SnapshotKey
	case api.AssessChangeImpact:
		r.Targets = slices.Clone(r.Targets)
		r.Change = copyEvidenceLabel(r.Change)
		return r, "UC12", r.Repository.SnapshotKey
	case api.LocateEditTargets:
		r.Intent.RequiredRoles = slices.Clone(r.Intent.RequiredRoles)
		r.Intent.OpenQuestions = slices.Clone(r.Intent.OpenQuestions)
		return r, "UC13", r.Repository.SnapshotKey
	case api.ValidateDrafts:
		if strings.TrimSpace(r.ExaminationId) == "" || len(r.Drafts) == 0 {
			return nil, "", ""
		}
		r.Drafts = slices.Clone(r.Drafts)
		return r, "UC14", p.Scope.SnapshotId
	case api.ExamineCodebase:
		r.Scope = copyEvidenceLabel(r.Scope)
		return r, "UC14", r.Repository.SnapshotKey
	}
	return nil, "", ""
}

func (p EvidenceProviders) assess(ctx context.Context, call api.AgentDispatch) (api.WorkflowReply, error) {
	request, uc, key := p.evidenceRequest(call.Request)
	if exam, ok := request.(api.ExamineCodebase); ok {
		if key != p.Scope.SnapshotId {
			const gap = "The requested revision is unavailable. Provide access to that revision or select an accessible snapshot."
			return api.ExaminationReply{SnapshotId: &key, Scope: exam.Scope, Gaps: []string{gap}, Clarification: []string{gap}}, nil
		}
		if err := records.MatchExamination(ctx, exam); err != nil {
			return nil, err
		}
	}
	owner := ReviewEvidenceOwner(uc)
	if owner == nil {
		return nil, errors.New("no evidence owner")
	}
	if _, ok := request.(api.AssessChangeImpactWithEvidenceCall); ok {
		owner = evidence.RunImpactEvidenceOwner
	} else if uc == "UC12" && p.Delta != nil {
		owner = func(ctx context.Context, port bc.WorkflowDispatchPort) error {
			return evidence.RunImpactOwnerWithDeltaProvider(ctx, port, p.Delta)
		}
	}
	d := bc.WorkflowDispatch{InvocationId: rand.Text(), Caller: call.Attempt.Caller, Attempt: &call.Attempt, Request: call.Request.(api.WorkflowCall), RepositoryEvidenceScope: &p.Scope}
	if _, ok := call.Request.(api.ValidateDrafts); ok {
		d.ModelEvidenceSelection = &bc.BoundModelSelection{Scope: p.Scope, ModelEntry: p.Entry}
	}
	if uc == "UC14" {
		if lane := records.ExaminationLane(ctx, d); lane != nil {
			p.Records = lane
		}
	}
	return p.runEvidence(ctx, d, uc, owner)
}

func copyEvidenceLabel(label *string) *string {
	if label == nil {
		return nil
	}
	return new(*label)
}
