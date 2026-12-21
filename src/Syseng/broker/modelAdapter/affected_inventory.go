package modeladapter

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func verifiedInventory(ctx context.Context, provider DraftInventoryProvider, candidate bc.UC01DraftCandidate, elements []DraftElement) (DraftInventory, error) {
	var empty DraftInventory
	inventory, err := provider(ctx, candidate, slices.Clone(elements))
	if err != nil {
		return empty, err
	}
	if len(elements) == 0 || inventory.Candidate != candidate || len(inventory.Elements) != len(elements) || inventory.ReadInputs == nil {
		return empty, errIncompleteDraft
	}
	seen := map[string]bool{}
	for _, input := range inventory.ReadInputs {
		if seen[input.StageName] || !draftLabels([]string{input.StageName, input.RevisionKey, input.Fingerprint}) {
			return empty, errIncompleteDraft
		}
		seen[input.StageName] = true
	}
	verified := DraftInventory{Candidate: candidate, Elements: map[string]DraftElementInventory{}, ReadInputs: slices.Clone(inventory.ReadInputs)}
	for _, element := range elements {
		entry, ok := inventory.Elements[element.ID]
		if _, duplicate := verified.Elements[element.ID]; !ok || duplicate || entry.Fingerprint != element.Fingerprint || !draftLabels(entry.ModelElements) || !draftLabels(entry.ModelingPatterns) || len(entry.Slices) == 0 {
			return empty, errIncompleteDraft
		}
		entry.ModelElements = slices.Clone(entry.ModelElements)
		entry.ModelingPatterns = slices.Clone(entry.ModelingPatterns)
		entry.Slices = slices.Clone(entry.Slices)
		verified.Elements[element.ID] = entry
	}
	return verified, nil
}

func draftLabels(values []string) bool {
	for _, label := range values {
		if strings.TrimSpace(label) == "" || strings.TrimSpace(label) != label {
			return false
		}
	}
	return len(values) > 0
}

func inventoryDelta(previous, current DraftInventory) (*bc.UC01AffectedDraft, error) {
	elements, patterns, touched := map[string]bool{}, map[string]bool{}, map[string]bool{}
	candidate := map[string]api.UC01ArtifactSlice{}
	// Identical bytes with changed inputs require fresh authorization for
	// every slice, including those with no structural difference.
	rebound := previous.Candidate == current.Candidate && !slices.Equal(previous.ReadInputs, current.ReadInputs)
	for index, snapshot := range []DraftInventory{previous, current} {
		for id, entry := range snapshot.Elements {
			changed := rebound || !reflect.DeepEqual(previous.Elements[id], current.Elements[id])
			if changed {
				for _, element := range entry.ModelElements {
					elements[element] = true
				}
				for _, pattern := range entry.ModelingPatterns {
					patterns[pattern] = true
				}
			}
			for _, slice := range entry.Slices {
				if !validArtifact(slice) {
					return nil, errIncompleteDraft
				}
				if changed {
					touched[slice.SliceId] = true
				}
				if index == 1 {
					if existing, ok := candidate[slice.SliceId]; ok && existing != slice {
						return nil, errIncompleteDraft
					}
					candidate[slice.SliceId] = slice
				}
			}
		}
	}
	if len(candidate) == 0 || len(touched) == 0 || (previous.Candidate == current.Candidate && !rebound) {
		return nil, errIncompleteDraft
	}
	result := &bc.UC01AffectedDraft{Candidate: current.Candidate, ReadInputs: current.ReadInputs, ModelElements: slices.Sorted(maps.Keys(elements)), ModelingPatterns: slices.Sorted(maps.Keys(patterns)), TouchedSlices: slices.Sorted(maps.Keys(touched))}
	for _, id := range slices.Sorted(maps.Keys(candidate)) {
		result.CandidateSlices = append(result.CandidateSlices, candidate[id])
	}
	return result, nil
}

func validArtifact(slice api.UC01ArtifactSlice) bool {
	switch slice.ModelPart {
	case api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartRequirements, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartBehaviour, api.UC01ModelPartVerificationCases:
		return draftLabels([]string{slice.SliceId})
	}
	return false
}
