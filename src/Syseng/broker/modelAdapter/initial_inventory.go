package modeladapter

import (
	"context"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
)

// BindInitial freezes both the reviewed edit and the unchanged context.
// Only the initial, predecessor-free Needs path may use this projection.
func (m NeedsInventory) BindInitial(base bc.BoundModelSelection, transition string) (func(Adapter) designwork.Open, error) {
	unchanged, err := m.freezeContext()
	if err != nil {
		return nil, err
	}
	m.Unchanged = nil
	provider, err := m.Provider(base, transition)
	if err != nil {
		return nil, err
	}
	sites := m.NameSites()
	return func(a Adapter) designwork.Open {
		a.unchanged = unchanged
		return a.NeedsSession(provider, sites)
	}, nil
}

func (m NeedsInventory) freezeContext() (unchangedRecords, error) {
	if len(m.Unchanged) == 0 {
		return nil, nil
	}
	if len(m.Before) != 1 || len(m.After) != 1 || !sameReviewedNote(m.Before[0], m.After[0]) {
		return nil, errIncompleteDraft
	}
	pins := make(unchangedRecords, len(m.Unchanged))
	for _, e := range m.Unchanged {
		if !draftLabels([]string{e.ID, e.Kind}) || !needsSHA256(e.Fingerprint) || e.ID == m.Before[0].Element.ID || pins[e.ID].ID != "" {
			return nil, errIncompleteDraft
		}
		pins[e.ID] = e
	}
	return pins, nil
}

func sameReviewedNote(a, b NeedsClassification) bool {
	old, next := a.Element, b.Element
	return old.Kind == "sysx:Note" && old.Kind == next.Kind && old.ID == next.ID && old.QualifiedName == next.QualifiedName && old.Fingerprint != next.Fingerprint &&
		a.NameConflict == nil && b.NameConflict == nil && slices.Equal(a.Labels.ModelElements, []string{old.ID}) && slices.Equal(a.Labels.ModelElements, b.Labels.ModelElements) &&
		slices.Equal(a.Labels.ModelingPatterns, []string{old.Kind}) && slices.Equal(a.Labels.ModelingPatterns, b.Labels.ModelingPatterns) && len(a.Labels.Slices) == 1 && slices.Equal(a.Labels.Slices, b.Labels.Slices)
}

type unchangedRecords map[string]DraftElement

// The shared records must match in both exports. Nothing is inferred from a
// file name or discarded merely because it belongs to a different stage.
func (pins unchangedRecords) projected(elements []DraftElement) ([]DraftElement, error) {
	if len(elements) != len(pins)+1 {
		return nil, errIncompleteDraft
	}
	seen := make(map[string]bool, len(elements))
	var edit []DraftElement
	for _, e := range elements {
		if seen[e.ID] {
			return nil, errIncompleteDraft
		}
		seen[e.ID] = true
		expected, ok := pins[e.ID]
		if !ok {
			edit = append(edit, e)
			continue
		}
		e.span = declarationSpan{}
		if e != expected {
			return nil, errIncompleteDraft
		}
	}
	if len(edit) != 1 {
		return nil, errIncompleteDraft
	}
	return edit, nil
}

func initialRead(call bc.ModelEvidenceCall) bool {
	r := call.DraftReadSet
	if r == nil || r.FirstNeedsLineage == nil || r.Predecessor != nil || r.CurrentStage != "Needs" || len(r.ApprovedInputs) != 0 || call.DraftPredecessor != nil {
		return false
	}
	l := r.FirstNeedsLineage
	return l.Base == r.Base && draftLabels([]string{l.ReservationId, l.OriginalEffectId, l.DesignVersion})
}

// The initial projection needs the entire immutable predecessor even when
// the changed note has no qualified name.
func (a Adapter) comparableSnapshots(ctx context.Context, call bc.ModelEvidenceCall, needBefore bool) ([]DraftElement, []DraftElement, error) {
	if a.unchanged == nil {
		return a.draftSnapshots(ctx, call, needBefore)
	}
	if !needBefore || !initialRead(call) {
		return nil, nil, errIncompleteDraft
	}
	before, after, err := a.draftSnapshots(ctx, call, true)
	if err != nil {
		return nil, nil, err
	}
	old, err := a.unchanged.projected(before)
	if err != nil {
		return nil, nil, err
	}
	next, err := a.unchanged.projected(after)
	if err != nil {
		return nil, nil, err
	}
	return old, next, nil
}
