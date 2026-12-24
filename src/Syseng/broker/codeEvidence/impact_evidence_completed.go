package codeevidence

import (
	"slices"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func qualifyCompletedImpact(comparison brokercontracts.CompletedImpactComparison, deltaVerified bool, repository brokercontracts.RepositoryEvidence, targets modelvalue.List[string], gaps []string) (brokercontracts.RepositoryEvidence, codecontracts.SubmittedChange, []string) {
	change := codecontracts.SubmittedChange{Targets: slices.Clone(targets)}
	disputed := make(map[string]struct{}, len(comparison.DisputedRelations))
	for _, identity := range comparison.DisputedRelations {
		if identity == "" {
			gaps = appendImpactGap(gaps, impactEvidenceComparisonUnavailableGap)
			continue
		}
		disputed[identity] = struct{}{}
		gaps = appendImpactGap(gaps, "unresolved relation witness: "+identity)
	}
	if !deltaVerified || comparison.Delta == nil {
		repository.Relations = filterImpactRelations(repository.Relations, nil, disputed)
		return repository, change, gaps
	}
	removedElements := make(map[string]struct{}, len(comparison.Delta.RemovedElements))
	for _, key := range comparison.Delta.RemovedElements {
		if key != "" {
			removedElements[key] = struct{}{}
		}
	}
	repository.Relations = filterImpactRelations(repository.Relations, removedElements, disputed)

	changed, gaps := completedImpactTargets(comparison.Delta, disputed, gaps)
	changed = distinctImpactStrings(changed)
	for _, key := range changed {
		if !slices.Contains(targets, key) {
			change.Targets = append(change.Targets, key)
		}
	}
	for _, key := range changed {
		if !slices.Contains(repository.Elements, key) {
			change.EvidencedElements = append(change.EvidencedElements, key)
		}
	}
	return repository, change, gaps
}

func completedImpactTargets(delta *brokercontracts.ObservedImpactDelta, disputed map[string]struct{}, gaps []string) ([]string, []string) {
	changed := []string{}
	for _, group := range [][]string{delta.IntroducedElements, delta.ModifiedElements, delta.RemovedElements} {
		for _, key := range group {
			if key == "" {
				gaps = appendImpactGap(gaps, impactEvidenceComparisonUnavailableGap)
				continue
			}
			changed = append(changed, key)
		}
	}
	for _, relation := range delta.RemovedRelations {
		if relation.Identity == "" || relation.Origin == "" || relation.Affected == nil || *relation.Affected == "" {
			gaps = appendImpactGap(gaps, "completed change comparison included an incomplete removed relation")
			continue
		}
		if _, blocked := disputed[relation.Identity]; blocked {
			continue
		}
		changed = append(changed, relation.Origin, *relation.Affected)
	}
	return changed, gaps
}
func completedImpactUnanchoredGaps(delta *brokercontracts.ObservedImpactDelta, repository brokercontracts.RepositoryEvidence, report codecontracts.ImpactReport, disputed modelvalue.List[string]) []string {
	if delta == nil {
		return nil
	}
	gaps := []string{}
	for _, relation := range delta.IntroducedRelations {
		if relation.Identity == "" || relation.Origin == "" || relation.Affected == nil || *relation.Affected == "" {
			gaps = appendImpactGap(gaps, "completed change comparison included an incomplete introduced relation")
			continue
		}
		if slices.Contains(disputed, relation.Identity) {
			continue
		}
		if !impactRelationObserved(repository.Relations, relation) {
			gaps = appendImpactGap(gaps, "completed introduced relation was not present in the verified head: "+relation.Identity)
			continue
		}
		if !impactPathReaches(report, relation.Origin) {
			gaps = appendImpactGap(gaps, "unresolved change root for introduced relation: "+relation.Identity)
		}
	}
	return gaps
}

func impactRelationObserved(relations modelvalue.List[brokercontracts.ImpactRelation], expected brokercontracts.ImpactRelation) bool {
	count := 0
	for _, relation := range relations {
		if relation.Identity == expected.Identity && relation.Origin == expected.Origin && relation.Affected != nil && expected.Affected != nil && *relation.Affected == *expected.Affected {
			count++
		}
	}
	return count == 1
}

func impactPathReaches(report codecontracts.ImpactReport, key string) bool {
	if slices.Contains(report.Direct, key) {
		return true
	}
	return slices.ContainsFunc(report.Downstream, func(path codecontracts.ImpactPath) bool { return path.Effect == key })
}
