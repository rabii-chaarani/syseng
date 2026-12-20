package gateway

import bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
import owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"

func (r *firstRun) sameEntry(s owner.FirstNeedsPreflight, g FirstUseGrant) bool {
	expected := FirstUseState{Base: s.Base, ProofID: s.ProofId, ProofRevision: s.ProofRevision, PolicyRevision: s.PolicyRevision, Version: s.FirstStateVersion}
	return !g.Ordinary && g.State == expected && continuousSession(r.session, g.Session)
}

func (r *firstRun) validFirstEffect(e bc.StagedEffect) bool {
	return e.FirstNeedsProposal != nil && e == (bc.StagedEffect{EffectId: r.reference, Kind: bc.EffectKindUpdateProject, Target: r.interview.Caller.ProjectId, FirstNeedsProposal: e.FirstNeedsProposal})
}
