package codeevidence

import (
	"slices"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func qualifyProposedImpact(proposal contracts.ProposedImpactFacts, repository brokercontracts.RepositoryEvidence, targets modelvalue.List[string]) (brokercontracts.RepositoryEvidence, codecontracts.SubmittedChange, *contracts.ProposedImpactFacts, []string) {
	applied := contracts.ProposedImpactFacts{}
	change := codecontracts.SubmittedChange{Targets: slices.Clone(targets)}
	gaps := []string{}
	effectiveElements, removed := qualifyProposalElements(proposal, repository.Elements, &applied, &gaps)
	ids := impactIdentities(proposal, repository.Relations)
	ids.accept(proposal, effectiveElements, &applied, &change, &gaps)
	for _, key := range slices.Concat(applied.IntroducedElements, applied.RemovedElements) {
		if !slices.Contains(targets, key) {
			change.Targets = append(change.Targets, key)
		}
	}
	change.EvidencedElements = distinctImpactStrings(applied.IntroducedElements)
	change.Superseded = distinctImpactStrings(change.Superseded)
	repository.Relations = filterImpactRelations(repository.Relations, removed, ids.contested())
	return repository, change, &applied, gaps
}

type impactIdentitiesByUse struct{ current, proposed, superseded map[string]int }

func impactIdentities(proposal contracts.ProposedImpactFacts, relations []brokercontracts.ImpactRelation) impactIdentitiesByUse {
	ids := impactIdentitiesByUse{map[string]int{}, map[string]int{}, impactStringCounts(proposal.RemovedRelations)}
	for _, r := range relations {
		if r.Identity != "" {
			ids.current[r.Identity]++
		}
	}
	for _, r := range proposal.AddedRelations {
		ids.proposed[r.Identity]++
	}
	for _, r := range proposal.Replacements {
		ids.superseded[r.Supersedes]++
		ids.proposed[r.Replacement.Identity]++
	}
	return ids
}

func (ids impactIdentitiesByUse) contested() map[string]struct{} {
	// A disputed supersession withholds its witness. A disputed element
	// removal cannot erase relationships supported by the current snapshot.
	contested := make(map[string]struct{})
	for id := range ids.superseded {
		if id != "" {
			contested[id] = struct{}{}
		}
	}
	for id := range ids.proposed {
		if ids.current[id] != 0 {
			contested[id] = struct{}{}
		}
	}
	return contested
}

func (ids impactIdentitiesByUse) accept(proposal contracts.ProposedImpactFacts, effective map[string]struct{}, applied *contracts.ProposedImpactFacts, change *codecontracts.SubmittedChange, gaps *[]string) {
	for _, identity := range proposal.RemovedRelations {
		current := ids.current[identity]
		if identity == "" || ids.superseded[identity] != 1 || current != 1 {
			*gaps = appendImpactGap(*gaps, impactProposedSupersessionGap(identity))
			continue
		}
		applied.RemovedRelations = append(applied.RemovedRelations, identity)
		change.Superseded = append(change.Superseded, identity)
	}
	for _, relation := range proposal.AddedRelations {
		qualified, gap := qualifiesProposedRelation(relation, "", ids.proposed[relation.Identity], ids.current, effective)
		if !qualified {
			*gaps = appendImpactGap(*gaps, gap)
			continue
		}
		applied.AddedRelations = append(applied.AddedRelations, relation)
		change.Relations = append(change.Relations, impactProposedRelation(relation))
	}
	for _, replacement := range proposal.Replacements {
		qualified, gap := qualifiesProposedRelation(replacement.Replacement, replacement.Supersedes, ids.proposed[replacement.Replacement.Identity], ids.current, effective)
		if !qualified {
			*gaps = appendImpactGap(*gaps, gap)
			continue
		}
		if ids.superseded[replacement.Supersedes] != 1 || ids.current[replacement.Supersedes] != 1 {
			*gaps = appendImpactGap(*gaps, impactProposedSupersessionGap(replacement.Supersedes))
			continue
		}
		applied.Replacements = append(applied.Replacements, replacement)
		change.Superseded = append(change.Superseded, replacement.Supersedes)
		change.Relations = append(change.Relations, impactProposedRelation(replacement.Replacement))
	}
}

func qualifiesProposedRelation(relation contracts.ProposedImpactRelation, supersedes string, identityCount int, current map[string]int, elements map[string]struct{}) (bool, string) {
	if relation.Identity == "" || relation.Origin == "" || relation.Affected == "" {
		return false, "proposed relation is incomplete"
	}
	if identityCount != 1 {
		return false, "proposed relation identity is repeated: " + relation.Identity
	}
	if _, ok := elements[relation.Origin]; !ok {
		return false, "proposed relation origin is unsupported: " + relation.Identity
	}
	if _, ok := elements[relation.Affected]; !ok {
		return false, "proposed relation endpoint is unsupported: " + relation.Identity
	}
	if supersedes == "" {
		if current[relation.Identity] != 0 {
			return false, "proposed relation identity collides with the snapshot: " + relation.Identity
		}
		return true, ""
	}
	if current[relation.Identity] != 0 && relation.Identity != supersedes {
		return false, "replacement relation identity collides with the snapshot: " + relation.Identity
	}
	return true, ""
}

func impactProposedRelation(relation contracts.ProposedImpactRelation) brokercontracts.ImpactRelation {
	affected := relation.Affected
	return brokercontracts.ImpactRelation{Identity: relation.Identity, Origin: relation.Origin, Affected: &affected}
}

func impactProposedSupersessionGap(identity string) string {
	if identity == "" {
		return "proposed relation supersession is empty"
	}
	return "proposed relation supersession is repeated or unobserved: " + identity
}
