package modeladapter

import (
	"context"
	"errors"
	"os"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) inspectDesignReview(ctx context.Context, c bc.ModelEvidenceCall) bc.ModelEvidenceResult {
	if os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" || c.Exchange == nil || strings.TrimSpace(c.Exchange.InvocationId) == "" || strings.TrimSpace(c.Exchange.RequestId) == "" {
		return blocked(c.Scope, "design review is disabled or unbound")
	}
	root, entry, err := canonicalStructureEntry(a, c.ModelEntry)
	if err != nil {
		return blocked(c.Scope, err.Error())
	}
	sources, err := modelSources(root, entry)
	if err != nil {
		return blocked(c.Scope, err.Error())
	}
	inventory := sourceGenerationProjector{root: root, inventory: make(map[string]string)}
	if err = inventory.recordInventory(sources); err != nil {
		return blocked(c.Scope, err.Error())
	}
	export, err := a.openModelAPIWithSources(ctx, root, sources)
	if err != nil {
		var failure modelLoadError
		if errors.As(err, &failure) {
			if source, e := inventory.sourceDocumentPath(failure.file); e == nil && source == entry {
				reason := "Cannot resolve " + entry + ": " + failure.message
				return bc.ModelEvidenceResult{Scope: c.Scope, DesignReview: &bc.DesignReviewEvidenceReceipt{ModelEntry: entry, Selected: bc.SelectedModelEvidence{ReadBlocker: &reason}}}
			}
		}
		return blocked(c.Scope, err.Error())
	}
	facts, err := export.reviewFacts(&inventory, entry)
	if err != nil {
		return blocked(c.Scope, err.Error())
	}
	return bc.ModelEvidenceResult{Scope: c.Scope, DesignReview: &bc.DesignReviewEvidenceReceipt{ModelEntry: entry, Selected: facts}}
}

func (export modelAPIExport) reviewFacts(inventory *sourceGenerationProjector, entry string) (bc.SelectedModelEvidence, error) {
	var facts bc.SelectedModelEvidence
	index, err := export.structureElementIndex()
	if err != nil {
		return facts, err
	}
	selected, err := export.entryMembers(inventory, entry, index)
	if err != nil {
		return facts, err
	}
	if err := reviewExpectations(&facts, export.elements, index, selected); err != nil {
		return facts, err
	}
	includeReviewImports(export.elements, index, selected)
	facts.Resolved = reviewMaterial(export.elements, index, selected)
	return facts, nil
}

// entryMembers attributes nested facts to their owning document. Siblings
// loaded for reference resolution cannot enlarge the selected inventory.
func (export modelAPIExport) entryMembers(inventory *sourceGenerationProjector, entry string, index map[string]apiElement) (map[string]bool, error) {
	selected := map[string]bool{}
	roots := map[string]bool{}
	for _, e := range export.elements {
		if e.SourceDocument == "" {
			continue
		}
		source, err := inventory.sourceDocumentPath(e.SourceDocument)
		if err != nil {
			return nil, err
		}
		roots[e.ID] = source == entry
	}
	for _, e := range export.elements {
		if e.IsLibraryElement {
			continue
		}
		current := e
		for steps := 0; ; steps++ {
			if steps > len(index) {
				return nil, errors.New("cyclic design ownership")
			}
			if included, known := roots[current.ID]; known {
				selected[e.ID] = included
				break
			}
			owner, ok := index[current.Owner.ID]
			if !ok {
				selected[e.ID] = inventory.onlySource == entry
				break
			}
			current = owner
		}
	}
	return selected, nil
}
