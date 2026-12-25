package modeladapter

import (
	"context"
	"encoding/hex"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func freezeNeedsClassifications(values []NeedsClassification) (map[string]NeedsClassification, error) {
	if len(values) == 0 {
		return nil, errIncompleteDraft
	}
	frozen, names := make(map[string]NeedsClassification, len(values)), make(map[string]bool, len(values))
	for _, value := range values {
		if !validNeedsClassification(value) || frozen[value.Element.ID].Element.ID != "" ||
			(value.Element.QualifiedName != "" && names[value.Element.QualifiedName]) {
			return nil, errIncompleteDraft
		}
		value.Labels = cloneNeedsLabels(value.Labels)
		frozen[value.Element.ID] = value
		if value.Element.QualifiedName != "" {
			names[value.Element.QualifiedName] = true
		}
	}
	return frozen, nil
}

func validNeedsClassification(value NeedsClassification) bool {
	e, labels := value.Element, value.Labels
	if !draftLabels([]string{e.ID, e.Kind}) || strings.TrimSpace(e.QualifiedName) != e.QualifiedName ||
		!needsSHA256(e.Fingerprint) || labels.Fingerprint != e.Fingerprint ||
		!uniqueNeedsLabels(labels.ModelElements) || !uniqueNeedsLabels(labels.ModelingPatterns) || len(labels.Slices) == 0 {
		return false
	}
	sliceIDs := make(map[string]bool, len(labels.Slices))
	for _, slice := range labels.Slices {
		if slice.ModelPart != api.UC01ModelPartNeedsAndUseCases || !validArtifact(slice) || sliceIDs[slice.SliceId] {
			return false
		}
		sliceIDs[slice.SliceId] = true
	}
	return true
}

func needsObservation(ctx context.Context, candidate bc.UC01DraftCandidate, expected map[string]NeedsClassification, elements []DraftElement) (DraftInventory, error) {
	if ctx == nil {
		return DraftInventory{}, errIncompleteDraft
	}
	if err := ctx.Err(); err != nil {
		return DraftInventory{}, err
	}
	if len(elements) == 0 || len(elements) != len(expected) {
		return DraftInventory{}, errIncompleteDraft
	}
	result := DraftInventory{Candidate: candidate, Elements: make(map[string]DraftElementInventory, len(expected)), ReadInputs: []api.UC01RevisionBinding{}}
	for _, element := range elements {
		want, ok := expected[element.ID]
		if !ok || result.Elements[element.ID].Fingerprint != "" || want.Element != element {
			return DraftInventory{}, errIncompleteDraft
		}
		result.Elements[element.ID] = cloneNeedsLabels(want.Labels)
	}
	return result, nil
}

func cloneNeedsLabels(labels DraftElementInventory) DraftElementInventory {
	labels.ModelElements = slices.Clone(labels.ModelElements)
	labels.ModelingPatterns = slices.Clone(labels.ModelingPatterns)
	labels.Slices = slices.Clone(labels.Slices)
	return labels
}

func uniqueNeedsLabels(labels []string) bool {
	seen := make(map[string]bool, len(labels))
	for _, label := range labels {
		if !draftLabels([]string{label}) || seen[label] {
			return false
		}
		seen[label] = true
	}
	return len(seen) > 0
}

func needsSHA256(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32 && hex.EncodeToString(decoded) == value
}
