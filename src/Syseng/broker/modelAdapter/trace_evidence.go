package modeladapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) resolveTraceAction(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	result := contracts.ModelEvidenceResult{Scope: call.Scope}
	if os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" {
		result.Blocker = stringPointer("UC09 trace evidence disabled by configuration")
		return result
	}
	binding, err := validateTraceModelBinding(call, contracts.EndpointKindActionEndpoint)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	export, err := a.traceModelExport(ctx, call, binding)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	identities, err := traceActionIdentities(export, binding.SelectionKey)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	lookup := contracts.TraceEndpointLookupResult{
		PinnedSelection:        binding,
		EstablishedEndpointIds: identities,
		Complete:               true,
	}
	if len(identities) == 1 {
		lookup.UniqueEndpointId = stringPointer(identities[0])
	}
	result.TraceSelection = &lookup
	return result
}

func (a Adapter) verifyTraceActions(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	result := contracts.ModelEvidenceResult{Scope: call.Scope}
	if os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" {
		result.Blocker = stringPointer("UC09 trace evidence disabled by configuration")
		return result
	}
	if call.TraceSelection != nil || call.TraceActions == nil {
		result.Blocker = stringPointer("UC09 model action verification request is incomplete")
		return result
	}
	actions := *call.TraceActions
	binding := actions.ForEndpoint.PinnedSelection
	if binding.EndpointKind != contracts.EndpointKindFunctionEndpoint || strings.TrimSpace(actions.ForEndpoint.EndpointId) == "" {
		result.Blocker = stringPointer("UC09 model action verification requires a resolved function endpoint")
		return result
	}
	if err := validateTraceModelEvidenceBinding(call, binding); err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	for _, actionID := range actions.ProposedActionIds {
		if strings.TrimSpace(actionID) == "" {
			result.Blocker = stringPointer("UC09 proposed model action identity is empty")
			return result
		}
	}
	export, err := a.traceModelExport(ctx, call, binding)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	identities, err := traceActionIdentities(export, "")
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	actionIndex := make(map[string]struct{}, len(identities))
	for _, identity := range identities {
		actionIndex[identity] = struct{}{}
	}
	verified := make([]string, 0, len(actions.ProposedActionIds))
	seen := make(map[string]struct{}, len(actions.ProposedActionIds))
	for _, actionID := range actions.ProposedActionIds {
		if _, duplicate := seen[actionID]; duplicate {
			continue
		}
		seen[actionID] = struct{}{}
		if _, established := actionIndex[actionID]; established {
			verified = append(verified, actionID)
		}
	}
	result.TraceActions = &contracts.TraceActionVerificationResult{ForActions: actions, VerifiedActionIds: verified}
	return result
}

func validateTraceModelBinding(call contracts.ModelEvidenceCall, endpointKind contracts.EndpointKind) (contracts.TraceEvidenceBinding, error) {
	if call.TraceSelection == nil || call.TraceActions != nil {
		return contracts.TraceEvidenceBinding{}, errors.New("UC09 model trace selection is missing or has an unrelated operation")
	}
	binding := *call.TraceSelection
	if err := validateTraceModelEvidenceBinding(call, binding); err != nil {
		return contracts.TraceEvidenceBinding{}, err
	}
	if binding.EndpointKind != endpointKind || strings.TrimSpace(binding.SelectionKey) == "" {
		return contracts.TraceEvidenceBinding{}, errors.New("UC09 model trace binding does not match the requested endpoint")
	}
	return binding, nil
}

func validateTraceModelEvidenceBinding(call contracts.ModelEvidenceCall, binding contracts.TraceEvidenceBinding) error {
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return errors.New("UC09 model trace exchange is incomplete")
	}
	if binding.Model.Scope != call.Scope || strings.TrimSpace(binding.Model.ModelEntry) == "" || binding.Model.ModelEntry != call.ModelEntry {
		return errors.New("UC09 model trace binding does not match the selected model entry")
	}
	if strings.TrimSpace(binding.Repository.ProjectId) == "" || strings.TrimSpace(binding.Repository.SnapshotId) == "" || binding.Repository.ProjectId != call.Scope.ProjectId {
		return errors.New("UC09 model trace repository scope is invalid")
	}
	if strings.TrimSpace(call.Scope.ProjectId) == "" || strings.TrimSpace(call.Scope.SnapshotId) == "" || strings.TrimSpace(call.ModelEntry) == "" {
		return errors.New("UC09 model trace scope is incomplete")
	}
	return validateTraceGraphSelection(binding.Graph)
}

func validateTraceGraphSelection(graph contracts.TraceRepositoryGraphSelection) error {
	if graph.Generation != nil {
		if strings.TrimSpace(*graph.Generation) == "" || (graph.Unavailable != nil && *graph.Unavailable) {
			return errors.New("UC09 trace graph receipt is malformed")
		}
		return nil
	}
	if graph.Unavailable != nil && *graph.Unavailable {
		return nil
	}
	return errors.New("UC09 trace graph receipt is unavailable")
}

func (a Adapter) traceModelExport(ctx context.Context, call contracts.ModelEvidenceCall, binding contracts.TraceEvidenceBinding) (modelAPIExport, error) {
	root, err := a.snapshotRoot()
	if err != nil {
		return modelAPIExport{}, err
	}
	entry, err := canonicalModelEntry(root, call.ModelEntry)
	if err != nil {
		return modelAPIExport{}, err
	}
	if filepath.ToSlash(entry) != binding.Model.ModelEntry {
		return modelAPIExport{}, errors.New("UC09 canonical model entry does not match the bound selection")
	}
	sources, err := modelSources(root, entry)
	if err != nil {
		return modelAPIExport{}, err
	}
	inventory := sourceGenerationProjector{root: root, inventory: make(map[string]string)}
	if err = inventory.recordInventory(sources); err != nil {
		return modelAPIExport{}, err
	}
	export, err := a.openModelAPIWithSources(ctx, root, sources)
	if err != nil {
		return modelAPIExport{}, fmt.Errorf("read bound model trace actions: %w", err)
	}
	index, err := export.structureElementIndex()
	if err != nil {
		return modelAPIExport{}, err
	}
	selected, err := export.entryMembers(&inventory, entry, index)
	if err != nil {
		return modelAPIExport{}, err
	}
	scoped := export.elements[:0]
	for _, e := range export.elements {
		if selected[e.ID] {
			scoped = append(scoped, e)
		}
	}
	export.elements = scoped
	return export, nil
}

func traceActionIdentities(export modelAPIExport, selection string) ([]string, error) {
	identities := make([]string, 0)
	seen := make(map[string]struct{})
	for _, element := range export.elements {
		if element.IsLibraryElement || !isTraceAction(element) ||
			(selection != "" && element.Name != selection && element.QualifiedName != selection) {
			continue
		}
		identity := strings.TrimSpace(element.QualifiedName)
		if identity == "" {
			return nil, errors.New("UC09 selected model action has no canonical identity")
		}
		if _, duplicate := seen[identity]; duplicate {
			continue
		}
		seen[identity] = struct{}{}
		identities = append(identities, identity)
	}
	return identities, nil
}

func isTraceAction(element apiElement) bool {
	return element.Type == "ActionDefinition" || strings.HasSuffix(element.Type, "ActionUsage")
}
