package codeevidence

import (
	"context"

	"slices"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func resolveImpactDelta(ctx context.Context, provider ImpactDeltaProvider, dispatch brokercontracts.WorkflowDispatch, call contracts.AssessChangeImpact, scope brokercontracts.EvidenceScope, generation string, exchange brokercontracts.EvidenceExchange, repository brokercontracts.RepositoryEvidence) (*ImpactDeltaReceipt, []string, error) {
	if provider == nil {
		return nil, []string{impactDeltaUnavailableGap}, nil
	}
	input := ImpactDeltaRequest{
		InvocationId: dispatch.InvocationId, Exchange: exchange, Call: call,
		Scope: scope, GraphGeneration: generation, Repository: repository,
	}
	input.Call.Targets = slices.Clone(call.Targets)
	if call.Change != nil {
		input.Call.Change = new(*call.Change)
	}
	input.Repository.Elements = slices.Clone(repository.Elements)
	input.Repository.Relations = slices.Clone(repository.Relations)
	for i, r := range input.Repository.Relations {
		if r.Affected != nil {
			input.Repository.Relations[i].Affected = new(*r.Affected)
		}
	}
	receipt, err := provider.ResolveImpactDelta(ctx, input)
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if err != nil || !validImpactDeltaReceipt(input, receipt) {
		return nil, []string{impactDeltaUnavailableGap}, nil
	}
	return &receipt, nil, nil
}

func validImpactDeltaReceipt(request ImpactDeltaRequest, receipt ImpactDeltaReceipt) bool {
	if receipt.Exchange != request.Exchange || receipt.Exchange.InvocationId != request.InvocationId ||
		strings.TrimSpace(receipt.Exchange.RequestId) == "" || receipt.Scope != request.Scope ||
		receipt.GraphGeneration == "" || receipt.GraphGeneration != request.GraphGeneration {
		return false
	}
	switch receipt.Kind {
	case ImpactDeltaKindProposed:
		return receipt.BaseScope == nil && receipt.BaseGraphGeneration == nil
	case ImpactDeltaKindCompleted:
		return receipt.BaseScope != nil && receipt.BaseScope.ProjectId == request.Scope.ProjectId &&
			strings.TrimSpace(receipt.BaseScope.SnapshotId) != "" && receipt.BaseScope.SnapshotId != request.Scope.SnapshotId &&
			receipt.BaseGraphGeneration != nil && strings.TrimSpace(*receipt.BaseGraphGeneration) != ""
	default:
		return false
	}
}

func normalizeImpactChange(targets modelvalue.List[string], repository brokercontracts.RepositoryEvidence, receipt ImpactDeltaReceipt) (codecontracts.SubmittedChange, []string) {
	change := codecontracts.SubmittedChange{
		Targets:           distinctImpactStrings(append(slices.Clone(targets), receipt.Change.Targets...)),
		EvidencedElements: distinctImpactStrings(receipt.Change.EvidencedElements),
	}
	gaps := []string{}
	if receipt.Kind == ImpactDeltaKindCompleted {
		if len(receipt.Change.Relations) > 0 {
			gaps = append(gaps, "completed delta included proposal-only relation facts")
		}
		return change, gaps
	}

	knownElements := make(map[string]struct{}, len(repository.Elements)+len(change.EvidencedElements))
	for _, element := range repository.Elements {
		knownElements[element] = struct{}{}
	}
	for _, element := range change.EvidencedElements {
		if strings.TrimSpace(element) == "" {
			gaps = appendImpactGap(gaps, "proposed delta included an empty evidenced element")
			continue
		}
		knownElements[element] = struct{}{}
	}
	currentRelations := make(map[string]struct{}, len(repository.Relations))
	for _, relation := range repository.Relations {
		if relation.Identity != "" {
			currentRelations[relation.Identity] = struct{}{}
		}
	}
	for _, identity := range distinctImpactStrings(receipt.Change.Superseded) {
		if _, established := currentRelations[identity]; !established {
			gaps = appendImpactGap(gaps, "proposed delta supersedes an unobserved relation: "+identity)
			continue
		}
		change.Superseded = append(change.Superseded, identity)
	}
	counts := make(map[string]int, len(receipt.Change.Relations))
	for _, relation := range receipt.Change.Relations {
		counts[relation.Identity]++
	}
	for _, relation := range receipt.Change.Relations {
		if strings.TrimSpace(relation.Identity) == "" || strings.TrimSpace(relation.Origin) == "" || relation.Affected == nil || strings.TrimSpace(*relation.Affected) == "" {
			gaps = appendImpactGap(gaps, "proposed delta included an incomplete relation")
			continue
		}
		if counts[relation.Identity] != 1 {
			gaps = appendImpactGap(gaps, "proposed delta repeated relation identity: "+relation.Identity)
			continue
		}

		if _, originKnown := knownElements[relation.Origin]; !originKnown {
			gaps = appendImpactGap(gaps, "proposed relation origin is unsupported: "+relation.Identity)
			continue
		}
		if _, affectedKnown := knownElements[*relation.Affected]; !affectedKnown {
			gaps = appendImpactGap(gaps, "proposed relation endpoint is unsupported: "+relation.Identity)
			continue
		}
		if _, collision := currentRelations[relation.Identity]; collision && !slices.Contains(change.Superseded, relation.Identity) {
			gaps = appendImpactGap(gaps, "proposed relation identity collides with the repository: "+relation.Identity)
			continue
		}
		change.Relations = append(change.Relations, relation)
	}
	return change, gaps
}

func distinctImpactStrings(values modelvalue.List[string]) modelvalue.List[string] {
	if len(values) == 0 {
		return modelvalue.List[string]{}
	}
	result := make(modelvalue.List[string], 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
