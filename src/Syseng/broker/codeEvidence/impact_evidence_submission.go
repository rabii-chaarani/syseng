package codeevidence

import (
	"context"
	"fmt"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

type impactSubmission struct {
	snapshot   impactEvidenceSnapshot
	change     codecontracts.SubmittedChange
	proposal   *contracts.ProposedImpactFacts
	comparison *impactEvidenceComparison
	gaps       []string
}

func (s *impactSubmission) observe(ctx context.Context, port brokercontracts.WorkflowDispatchPort, d brokercontracts.WorkflowDispatch, q contracts.AssessChangeImpactWithEvidenceCall) error {
	if d.RepositoryEvidenceScope == nil {
		s.gaps = []string{impactEvidenceSnapshotUnavailableGap}
	} else {
		var err error
		s.snapshot, s.gaps, err = readImpactEvidenceSnapshot(ctx, port, d, *d.RepositoryEvidenceScope, q.Targets)
		if err != nil {
			return err
		}
	}
	if q.Kind == contracts.ImpactChangeKindCompleted {
		return s.compare(ctx, port, d, q)
	}
	if q.Proposal == nil || !s.snapshot.verified {
		s.gaps = appendImpactGap(s.gaps, impactEvidenceProposalUnavailableGap)
		return nil
	}
	var missing []string
	s.snapshot.repository, s.change, s.proposal, missing = qualifyProposedImpact(*q.Proposal, s.snapshot.repository, q.Targets)
	s.gaps = distinctImpactStrings(append(s.gaps, missing...))
	return nil
}

func (s *impactSubmission) compare(ctx context.Context, port brokercontracts.WorkflowDispatchPort, d brokercontracts.WorkflowDispatch, q contracts.AssessChangeImpactWithEvidenceCall) error {
	if s.snapshot.verified {
		if base, ok := impactEvidenceBaseScope(q, d, *d.RepositoryEvidenceScope); ok {
			c, gaps, err := readImpactEvidenceComparison(ctx, port, d, *d.RepositoryEvidenceScope, *base, s.snapshot, q.Targets)
			if err != nil {
				return err
			}
			s.gaps = distinctImpactStrings(append(s.gaps, gaps...))
			s.comparison = c
		}
	}
	if s.comparison == nil {
		s.gaps = appendImpactGap(s.gaps, impactEvidenceComparisonUnavailableGap)
		return nil
	}
	c := s.comparison
	s.snapshot.repository, s.change, s.gaps = qualifyCompletedImpact(c.evidence, c.deltaVerified, s.snapshot.repository, q.Targets, s.gaps)
	return nil
}

func (s impactSubmission) reply(kind contracts.ImpactChangeKind, scope *brokercontracts.EvidenceScope, terminal impactTerminal) contracts.ChangeImpactEvidenceReply {
	trace := terminal.assessment.trace
	reply := contracts.ChangeImpactEvidenceReply{Kind: kind, AppliedProposal: s.proposal,
		UnresolvedChangeEvidence: terminal.assessment.unresolvedChangeEvidence,
		Direct:                   trace.Direct, Downstream: trace.Downstream, UnresolvedTargets: trace.UnresolvedTargets,
		UnresolvedRelations: trace.UnresolvedRelations, Incomplete: terminal.state == impactPartialReported}
	if s.snapshot.verified {
		reply.SnapshotId = new(scope.SnapshotId)
	}
	if s.comparison != nil && s.comparison.deltaVerified {
		reply.BaseSnapshotId = new(s.comparison.evidence.Base.SnapshotId)
	}
	return reply
}

type impactEvidenceAssessment struct {
	terminal impactTerminal
	steps    []modelruntime.Step
}

func runImpactEvidenceAssessment(ctx context.Context, repository brokercontracts.RepositoryEvidence, change codecontracts.SubmittedChange, gaps []string, completed *impactEvidenceComparison) (impactEvidenceAssessment, error) {
	out, steps, err := RunAssessCodeChangeImpactWorkflow(ctx, AssessCodeChangeImpactWorkflowInput{
		SubmittedRepository: repository,
		SubmittedChange:     change,
	}, modelruntime.Providers{})
	if err != nil {
		return impactEvidenceAssessment{}, fmt.Errorf("run UC12 impact assessment: %w", err)
	}
	if completed != nil && completed.deltaVerified {
		for _, gap := range completedImpactUnanchoredGaps(completed.evidence.Delta, repository, out.Report, completed.evidence.DisputedRelations) {
			gaps = appendImpactGap(gaps, gap)
		}
	}
	return impactEvidenceAssessment{terminal: retainImpactTerminal(out.Report, gaps), steps: steps}, nil
}
