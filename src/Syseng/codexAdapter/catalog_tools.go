package codexAdapter

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

type toolSchema map[string]any

func toolObject(fields toolSchema, required ...string) toolSchema {
	return toolSchema{"type": "object", "properties": fields, "required": required, "additionalProperties": false}
}

func registerCatalog(c catalog) {
	text := toolSchema{"type": "string"}
	key := toolSchema{"type": "string", "pattern": `\S`}
	list := toolSchema{"type": "array", "items": text}
	nonempty := toolSchema{"type": "array", "items": text, "minItems": 1}
	model := toolObject(toolSchema{"modelEntry": key, "snapshotKey": key}, "modelEntry", "snapshotKey")
	repository := toolObject(toolSchema{"snapshotKey": key}, "snapshotKey")
	correction := toolObject(toolSchema{"unresolvedSelection": text, "replacementSelection": text}, "unresolvedSelection", "replacementSelection")
	intent := toolObject(toolSchema{"requiredRoles": list, "openQuestions": list}, "requiredRoles", "openQuestions")
	use := toolSchema{"type": "string", "enum": []string{"setup", "comparison"}}

	addCatalogTool[contracts.DesignCall, contracts.DesignReply](c, observationwire.DesignOperation, json.RawMessage(designInputSchema))
	addCatalogTool[contracts.StartPlanning, contracts.PlanningReply](c, "syseng_plan_start", toolObject(toolSchema{"modelRevision": key, "scenarioSelections": nonempty}, "modelRevision", "scenarioSelections"))
	addCatalogTool[contracts.ContinuePlanning, contracts.PlanningReply](c, "syseng_plan_continue", toolObject(toolSchema{"requestId": key, "corrections": toolSchema{"type": "array", "items": correction}}, "requestId", "corrections"))
	addCatalogTool[contracts.GenerateComponentStructure, contracts.ComponentStructureReply](c, componentStructureTool, toolObject(toolSchema{"model": model, "selection": text, "intendedUse": use}, "model", "intendedUse"))
	addCatalogTool[contracts.GenerateScaffold, contracts.ScaffoldReply](c, repositoryScaffoldTool, toolObject(toolSchema{"model": model}, "model"))
	addCatalogTool[contracts.GenerateSource, contracts.SourceGenerationReply](c, sourceGenerationTool, json.RawMessage(sourceGenerationInputSchema))
	addCatalogTool[contracts.SelectTests, contracts.TestSelectionReply](c, selectTestsTool, toolObject(toolSchema{"repository": repository, "changedPaths": list}, "repository", "changedPaths"))
	addCatalogTool[contracts.AssessChangeImpact, contracts.ChangeImpactReply](c, "syseng_assess_impact", toolObject(toolSchema{"repository": repository, "targets": list, "change": text}, "repository", "targets"))
	addCatalogTool[contracts.LocateEditTargets, contracts.EditLocationReply](c, locateEditTargetsTool, toolObject(toolSchema{"repository": repository, "intent": intent}, "repository", "intent"))
	addCatalogTool[contracts.ExamineCodebase, contracts.ExaminationReply](c, "syseng_examine_codebase", toolObject(toolSchema{"repository": repository, "scope": text}, "repository"))
	addCatalogTool[contracts.ValidateDrafts, contracts.DraftValidationReply](c, "syseng_validate_drafts", toolObject(toolSchema{"examinationId": key, "drafts": nonempty}, "examinationId", "drafts"))
}
