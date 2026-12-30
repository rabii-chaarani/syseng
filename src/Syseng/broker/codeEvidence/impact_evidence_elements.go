package codeevidence

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func filterImpactRelations(relations modelvalue.List[brokercontracts.ImpactRelation], removedElements, disputed map[string]struct{}) modelvalue.List[brokercontracts.ImpactRelation] {
	filtered := make(modelvalue.List[brokercontracts.ImpactRelation], 0, len(relations))
	for _, relation := range relations {
		if _, blocked := disputed[relation.Identity]; blocked {
			continue
		}
		if _, removed := removedElements[relation.Origin]; removed {
			continue
		}
		if relation.Affected != nil {
			if _, removed := removedElements[*relation.Affected]; removed {
				continue
			}
		}
		filtered = append(filtered, relation)
	}
	return filtered
}

func impactProposedElementGap(kind, key string) string {
	if key == "" {
		return "proposed " + kind + " element is empty"
	}
	return "proposed " + kind + " element is repeated, conflicting, or unsupported: " + key
}

func impactStringCounts(values []string) map[string]int {
	counts := make(map[string]int, len(values))
	for _, value := range values {
		counts[value]++
	}
	return counts
}

func qualifyProposalElements(proposal contracts.ProposedImpactFacts, elements []string, applied *contracts.ProposedImpactFacts, gaps *[]string) (map[string]struct{}, map[string]struct{}) {
	currentElements := impactStringCounts(elements)
	introducedCounts, removedCounts := impactStringCounts(proposal.IntroducedElements), impactStringCounts(proposal.RemovedElements)
	effectiveElements := make(map[string]struct{})
	for key, count := range currentElements {
		if count == 1 {
			effectiveElements[key] = struct{}{}
		}
	}
	removed := map[string]struct{}{}
	for _, key := range proposal.IntroducedElements {
		if key == "" || introducedCounts[key] != 1 || removedCounts[key] != 0 || currentElements[key] != 0 {
			*gaps = appendImpactGap(*gaps, impactProposedElementGap("introduced", key))
			continue
		}
		effectiveElements[key] = struct{}{}
		applied.IntroducedElements = append(applied.IntroducedElements, key)
	}
	for _, key := range proposal.RemovedElements {
		if key == "" || removedCounts[key] != 1 || introducedCounts[key] != 0 || currentElements[key] != 1 {
			*gaps = appendImpactGap(*gaps, impactProposedElementGap("removed", key))
			continue
		}
		removed[key] = struct{}{}
		delete(effectiveElements, key)
		applied.RemovedElements = append(applied.RemovedElements, key)
	}
	return effectiveElements, removed
}
