package observationwire

import (
	"maps"
	"sync"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const ImpactEvidenceOperation = "syseng_assess_impact_with_evidence"

var impactCatalog = sync.OnceValue(func() map[string]CatalogTool {
	tools := maps.Clone(baseCatalog())
	tools[ImpactEvidenceOperation] = catalogTool[api.AssessChangeImpactWithEvidenceCall, api.ChangeImpactEvidenceReply](impactEvidenceSchema())
	return tools
})

func catalog() map[string]CatalogTool {
	if bc.ImpactEvidenceEnabled() {
		return impactCatalog()
	}
	return baseCatalog()
}

func impactEvidenceSchema() toolSchema {
	text := toolSchema{"type": "string"}
	list := func(item toolSchema) toolSchema { return toolSchema{"type": "array", "items": item} }
	repository := toolObject(toolSchema{"snapshotKey": toolSchema{"type": "string", "pattern": "[^\t-\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]"}}, "snapshotKey")
	relation := toolObject(toolSchema{"identity": text, "origin": text, "affected": text}, "identity", "origin", "affected")
	replacement := toolObject(toolSchema{"supersedes": text, "replacement": relation}, "supersedes", "replacement")
	proposal := toolObject(toolSchema{"introducedElements": list(text), "removedElements": list(text),
		"removedRelations": list(text), "addedRelations": list(relation), "replacements": list(replacement)})
	delete(proposal, "required")
	// A missing mode-specific field represents a gap. The other mode's field is invalid.
	schema := toolObject(toolSchema{"repository": repository, "targets": list(text), "kind": toolSchema{"type": "string", "enum": []string{"proposed", "completed"}},
		"proposal": proposal, "completedBase": repository}, "repository", "targets", "kind")
	schema["if"] = toolSchema{"properties": toolSchema{"kind": toolSchema{"const": "proposed"}}}
	schema["then"] = toolSchema{"not": toolSchema{"required": []string{"completedBase"}}}
	schema["else"] = toolSchema{"not": toolSchema{"required": []string{"proposal"}}}
	return schema
}
