package modeladapter

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// NeedsClassification associates one complete resolved record with its reviewed selectors.
type NeedsClassification struct {
	Element      DraftElement
	Labels       DraftElementInventory
	NameConflict *NeedsNameSite
}

// NeedsInventory is provisioned independently of the proposal and the two live exports.
type NeedsInventory struct {
	Candidate        bc.UC01DraftCandidate
	TransitionDigest string
	Before, After    []NeedsClassification
	Unchanged        []DraftElement
}

// Provider freezes both complete exports for the first Needs edit only. The managed
// caller establishes the absence of earlier inputs from the original protected head.
func (m NeedsInventory) Provider(base bc.BoundModelSelection, transitionDigest string) (DraftInventoryProvider, error) {
	if len(m.Unchanged) != 0 || !draftLabels([]string{base.Scope.ProjectId, base.Scope.SnapshotId, base.ModelEntry}) || m.Candidate.StageName != "Needs" || m.Candidate.Base != base ||
		!needsSHA256(m.Candidate.Fingerprint) || !needsSHA256(m.TransitionDigest) || m.TransitionDigest != transitionDigest {
		return nil, errIncompleteDraft
	}
	before, err := freezeNeedsClassifications(m.Before)
	if err != nil {
		return nil, err
	}
	after, err := freezeNeedsClassifications(m.After)
	if err != nil {
		return nil, err
	}
	afterCandidate, beforeCandidate := m.Candidate, m.Candidate
	beforeCandidate.Fingerprint = ""
	return func(ctx context.Context, candidate bc.UC01DraftCandidate, elements []DraftElement) (DraftInventory, error) {
		if candidate == beforeCandidate {
			return needsObservation(ctx, candidate, before, elements)
		}
		if candidate == afterCandidate {
			return needsObservation(ctx, candidate, after, elements)
		}
		return DraftInventory{}, errIncompleteDraft
	}, nil
}
