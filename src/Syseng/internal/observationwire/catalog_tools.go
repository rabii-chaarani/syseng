package observationwire

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type toolSchema map[string]any

func toolObject(fields toolSchema, required ...string) toolSchema {
	return toolSchema{"type": "object", "properties": fields, "required": required, "additionalProperties": false}
}

func newCatalog() map[string]CatalogTool {
	text := toolSchema{"type": "string"}
	key := toolSchema{"type": "string", "pattern": `\S`}
	list := toolSchema{"type": "array", "items": text}
	nonempty := toolSchema{"type": "array", "items": text, "minItems": 1}
	model := toolObject(toolSchema{"modelEntry": key, "snapshotKey": key}, "modelEntry", "snapshotKey")
	repository := toolObject(toolSchema{"snapshotKey": key}, "snapshotKey")
	correction := toolObject(toolSchema{"unresolvedSelection": text, "replacementSelection": text}, "unresolvedSelection", "replacementSelection")
	intent := toolObject(toolSchema{"requiredRoles": list, "openQuestions": list}, "requiredRoles", "openQuestions")
	use := toolSchema{"type": "string", "enum": []string{"setup", "comparison"}}

	return map[string]CatalogTool{
		DesignOperation:              catalogTool[contracts.DesignCall, contracts.DesignReply](json.RawMessage(NativeDesignSchema())),
		"syseng_plan_start":          catalogTool[contracts.StartPlanning, contracts.PlanningReply](toolObject(toolSchema{"modelRevision": key, "scenarioSelections": nonempty}, "modelRevision", "scenarioSelections")),
		"syseng_plan_continue":       catalogTool[contracts.ContinuePlanning, contracts.PlanningReply](toolObject(toolSchema{"requestId": key, "corrections": toolSchema{"type": "array", "items": correction}}, "requestId", "corrections")),
		"syseng_component_structure": catalogTool[contracts.GenerateComponentStructure, contracts.ComponentStructureReply](toolObject(toolSchema{"model": model, "selection": text, "intendedUse": use}, "model", "intendedUse")),
		"syseng_repository_scaffold": catalogTool[contracts.GenerateScaffold, contracts.ScaffoldReply](toolObject(toolSchema{"model": model}, "model")),
		SourceGenerationOperation:    catalogTool[contracts.GenerateSource, contracts.SourceGenerationReply](json.RawMessage(SourceGenerationInputSchema)),
		"syseng_select_tests":        catalogTool[contracts.SelectTests, contracts.TestSelectionReply](toolObject(toolSchema{"repository": repository, "changedPaths": list}, "repository", "changedPaths")),
		"syseng_assess_impact":       catalogTool[contracts.AssessChangeImpact, contracts.ChangeImpactReply](toolObject(toolSchema{"repository": repository, "targets": list, "change": text}, "repository", "targets")),
		"syseng_locate_edit_targets": catalogTool[contracts.LocateEditTargets, contracts.EditLocationReply](toolObject(toolSchema{"repository": repository, "intent": intent}, "repository", "intent")),
		"syseng_examine_codebase":    catalogTool[contracts.ExamineCodebase, contracts.ExaminationReply](toolObject(toolSchema{"repository": repository, "scope": text}, "repository")),
		"syseng_validate_drafts":     catalogTool[contracts.ValidateDrafts, contracts.DraftValidationReply](toolObject(toolSchema{"examinationId": key, "drafts": nonempty}, "examinationId", "drafts")),
	}
}
