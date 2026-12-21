package modeladapter

import (
	"path/filepath"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func invalidContractSetupReceipt(scope contracts.EvidenceScope, entry, root string, report contractSetupValidationReport) *contracts.ModelEvidenceResult {
	unit := contracts.SourceGenerationUnit{
		QualifiedName: filepath.ToSlash(entry), Declarations: []contracts.SourceDeclaration{},
		UnresolvedDependencies: []string{}, Gaps: []string{},
	}
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Severity == "error" {
			unit.Gaps = appendUnique(unit.Gaps, contractSetupDiagnosticGap(root, diagnostic))
		}
	}
	if len(unit.Gaps) == 0 {
		return nil
	}
	receipt := contracts.SourceGenerationReceipt{
		Selection: contracts.BoundModelSelection{Scope: scope, ModelEntry: entry},
		Units:     []contracts.SourceGenerationUnit{unit},
	}
	return &contracts.ModelEvidenceResult{Scope: scope, SourceGeneration: &receipt}
}
