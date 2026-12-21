package modeladapter

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) InspectContracts(ctx context.Context, call contracts.ModelEvidenceCall) (result contracts.ModelEvidenceResult) {
	result.Scope = call.Scope
	if call.Exchange != nil {
		exchange := *call.Exchange
		result.Exchange = &exchange
	}
	defer func() {
		if call.Exchange != nil {
			exchange := *call.Exchange
			result.Exchange = &exchange
		}
	}()

	if os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") != "1" {
		return blocked(call.Scope, "artifact setup contract inspection is disabled")
	}
	if ctx == nil {
		return blocked(call.Scope, "artifact setup contract inspection requires a context")
	}
	if err := ctx.Err(); err != nil {
		return blocked(call.Scope, "artifact setup contract inspection was canceled")
	}
	if call.Operation != contracts.ModelEvidenceOperationInspectSourceGeneration {
		return blocked(call.Scope, "artifact setup contract inspection requires inspectSourceGeneration")
	}
	if call.Scope != a.Scope {
		return blocked(call.Scope, "model evidence scope does not match the selected snapshot")
	}
	if strings.TrimSpace(a.Scope.ProjectId) == "" || strings.TrimSpace(a.Scope.SnapshotId) == "" {
		return blocked(call.Scope, "model adapter scope is not configured")
	}
	root, entry, refusal := a.sourceGenerationEntry(call)
	if refusal != nil {
		return *refusal
	}
	if refusal := readSourceGenerationEntry(ctx, call.Scope, root, entry); refusal != nil {
		return *refusal
	}
	return a.exportContractSetup(ctx, call, root, entry)
}

func (a Adapter) exportContractSetup(ctx context.Context, call contracts.ModelEvidenceCall, root, entry string) contracts.ModelEvidenceResult {
	sources, err := modelSources(root, entry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	sysml, err := a.pinnedSysML()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	validation, err := validateContractSetupModel(ctx, root, sysml, sources)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if invalidModel := invalidContractSetupReceipt(call.Scope, entry, root, validation); invalidModel != nil {
		return *invalidModel
	}
	export, err := exportModelAPI(ctx, root, sysml, sources)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	model, err := newScenarioAPIModel(export)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	projector, err := newSourceGenerationProjector(root, sources, model)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	receipt := contracts.SourceGenerationReceipt{
		Selection: contracts.BoundModelSelection{Scope: call.Scope, ModelEntry: entry},
		Units:     projector.reachedUnits(projector.entryDefinitions(entry)),
	}
	if ctx.Err() != nil {
		return blocked(call.Scope, "artifact setup contract inspection was canceled")
	}
	restrictToDeclarationOnlyScope(projector, model, &receipt)
	return contracts.ModelEvidenceResult{Scope: call.Scope, SourceGeneration: &receipt}
}

func validateContractSetupModel(ctx context.Context, root, sysml string, sources []string) (validationReport, error) {
	args := append([]string{"-no-record-cache", "-validate", "-format", "json"}, sources...)
	output, stderr, commandErr := runModelValidation(ctx, root, root, sysml, args...)
	if workerReportUnavailable(output, commandErr) {
		return validationReport{}, fmt.Errorf(commandFailure("OpenSysML model resolution", stderr, commandErr))
	}
	var report validationReport
	if err := json.Unmarshal(output, &report); err != nil {
		return validationReport{}, fmt.Errorf("%s", commandFailure("OpenSysML model resolution report", stderr, err))
	}
	if commandErr != nil && len(report.Diagnostics) == 0 {
		return validationReport{}, fmt.Errorf("%s", commandFailure("OpenSysML model resolution", stderr, commandErr))
	}
	return report, nil
}

func invalidContractSetupReceipt(scope contracts.EvidenceScope, entry, root string, report validationReport) *contracts.ModelEvidenceResult {
	if report.Status == "holds" || len(report.Diagnostics) == 0 {
		return nil
	}
	unit := contracts.SourceGenerationUnit{
		QualifiedName: filepath.ToSlash(entry), Declarations: []contracts.SourceDeclaration{},
		UnresolvedDependencies: []string{}, Gaps: []string{},
	}
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Severity != "error" {
			continue
		}
		location := diagnostic.File
		if filepath.IsAbs(location) {
			if relative, ok := relativeTo(root, location); ok {
				location = filepath.ToSlash(relative)
			}
		}
		if location != "" && diagnostic.Line > 0 {
			location = fmt.Sprintf("%s:%d:%d", location, diagnostic.Line, diagnostic.Column)
		}
		cause := strings.TrimSpace(diagnostic.Message)
		if cause == "" {
			cause = "OpenSysML reported an invalid selected model"
		}
		if location != "" {
			cause = fmt.Sprintf("OpenSysML model syntax is invalid at %s: %s", location, cause)
		} else {
			cause = "OpenSysML model syntax is invalid: " + cause
		}
		unit.Gaps = appendUnique(unit.Gaps, cause)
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

func restrictToDeclarationOnlyScope(projector *sourceGenerationProjector, model *scenarioAPIModel, receipt *contracts.SourceGenerationReceipt) {
	definitions := make(map[string]apiElement, len(projector.definitions))
	for _, definition := range projector.definitions {
		definitions[definition.QualifiedName] = definition
	}
	unitIndexes := make(map[string]int, len(receipt.Units))
	incompatible := false
	for index := range receipt.Units {
		unit := &receipt.Units[index]
		unitIndexes[unit.QualifiedName] = index
		definition, exists := definitions[unit.QualifiedName]
		cause := declarationOnlyIncompatibility(projector, model, definition, exists)
		if cause != "" {
			unit.Gaps = appendUnique(unit.Gaps, cause)
			incompatible = true
		}
	}
	for _, definition := range projector.definitions {
		if _, exists := unitIndexes[definition.QualifiedName]; exists {
			continue
		}
		cause := declarationOnlyIncompatibility(projector, model, definition, true)
		if cause == "" {
			continue
		}
		unit, _ := projector.projectDefinition(definition)
		unit.Gaps = appendUnique(unit.Gaps, cause)
		receipt.Units = append(receipt.Units, unit)
		incompatible = true
	}
	if incompatible {
		for index := range receipt.Units {
			receipt.Units[index].Declarations = []contracts.SourceDeclaration{}
		}
	}
	sort.Slice(receipt.Units, func(i, j int) bool {
		return receipt.Units[i].QualifiedName < receipt.Units[j].QualifiedName
	})
}

func declarationOnlyIncompatibility(projector *sourceGenerationProjector, model *scenarioAPIModel, definition apiElement, exists bool) string {
	name := definition.QualifiedName
	if !exists {
		return fmt.Sprintf("OpenSysML declaration evidence is unavailable for %s", name)
	}
	if definition.Type == "ActionDefinition" {
		return fmt.Sprintf("ActionDefinition is imperative and cannot be emitted as a declaration-only contract: %s", name)
	}
	if definition.Type != "CalculationDefinition" && definition.Type != "PartDefinition" {
		return fmt.Sprintf("unit kind is not a supported declaration definition: %s (%s)", name, definition.Type)
	}
	if definition.IsAbstract == nil {
		return fmt.Sprintf("OpenSysML omitted explicit abstraction evidence for %s", name)
	}
	if !*definition.IsAbstract {
		return fmt.Sprintf("unit is not explicitly abstract: %s", name)
	}
	if hasExecutableModelEvidence(projector, model, definition) {
		return fmt.Sprintf("unit contains unprojected executable or behavior-bearing evidence: %s", name)
	}
	return ""
}

func hasProjectedBody(unit contracts.SourceGenerationUnit) bool {
	for _, declaration := range unit.Declarations {
		if declaration.Body != nil {
			return true
		}
	}
	return false
}

func behaviorInsideUnit(projector *sourceGenerationProjector, model *scenarioAPIModel, definition apiElement) *apiElement {
	for _, element := range model.elements {
		if element.IsLibraryElement || element.ID == definition.ID || !isImperativeAPIType(element.Type) {
			continue
		}
		if owner := projector.containingDefinition(element.ID); owner.ID == definition.ID {
			behavior := element
			return &behavior
		}
	}
	return nil
}

func hasExecutableModelEvidence(projector *sourceGenerationProjector, model *scenarioAPIModel, definition apiElement) bool {
	for _, element := range model.elements {
		if element.IsLibraryElement || element.ID == definition.ID {
			continue
		}
		if owner := projector.containingDefinition(element.ID); owner.ID != definition.ID {
			continue
		}
		if isImperativeAPIType(element.Type) || element.Type == "FeatureValue" || element.Type == "ResultExpressionMembership" {
			return true
		}
	}
	return false
}

func isImperativeAPIType(elementType string) bool {
	return elementType == "ActionDefinition" || strings.HasSuffix(elementType, "ActionUsage") ||
		elementType == "StateDefinition" || strings.HasSuffix(elementType, "StateUsage") ||
		elementType == "TransitionDefinition" || strings.HasSuffix(elementType, "TransitionUsage")
}
