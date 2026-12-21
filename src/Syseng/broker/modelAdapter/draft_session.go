package modeladapter

import (
	"context"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
)

// DraftSession keeps inspection and registered checks on the same snapshot.
// Wait for the adapter to stop before removing its isolated input directory.
func (a Adapter) DraftSession(inventory DraftInventoryProvider) designwork.Open {
	return func(ctx context.Context, sources []bc.UC01WorkingDraftSource, files []bc.SourceFile) (designwork.Session, error) {
		for _, src := range sources {
			for _, file := range src.Overlay {
				for _, proposed := range files {
					if strings.EqualFold(proposed.Path, file.Path) {
						return designwork.Session{}, errIncompleteDraft
					}
				}
			}
		}
		staged, cleanup, err := a.WithApprovedSources(ctx, sources)
		if err != nil {
			return designwork.Session{}, err
		}
		run, cancel := context.WithCancel(ctx)
		req := make(chan bc.ModelEvidenceCall)
		res := make(chan bc.ModelEvidenceResult)
		done := make(chan struct{})
		go func() { defer close(done); _ = staged.Run(run, bc.ModelEvidencePort{Request: req, Result: res}) }()
		return designwork.Session{
			Inspect: func(ctx context.Context, q bc.ModelEvidenceCall, prior *DraftInventory) (bc.ModelEvidenceResult, *DraftInventory) {
				return staged.inspectDraft(ctx, q, inventory, prior)
			},
			Validation: bc.ModelEvidencePortPeer{Request: req, Result: res},
			Close:      func() { cancel(); <-done; cleanup() },
		}, nil
	}
}
