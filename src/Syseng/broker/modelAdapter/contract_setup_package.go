package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

// Package-owned behavior has no source definition to carry its diagnostic.
// Inspect the full typed export, including sibling files in the selection.
func rejectPackageBehavior(p *sourceGenerationProjector, receipt *contracts.SourceGenerationReceipt) bool {
	incompatible := false
	for _, e := range p.model.elements {
		if e.IsLibraryElement || !contractBehavior(e.Type) || p.containingDefinition(e.ID).ID != "" {
			continue
		}
		name := e.QualifiedName
		if name == "" {
			name = receipt.Selection.ModelEntry
		}
		receipt.Units = append(receipt.Units, contracts.SourceGenerationUnit{QualifiedName: name, Gaps: []string{"imperative or executable model evidence: " + name + " (" + e.Type + ")"}})
		incompatible = true
	}
	return incompatible
}
