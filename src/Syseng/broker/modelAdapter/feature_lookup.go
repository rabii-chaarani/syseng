package modeladapter

import (
	"context"
	"errors"
	"os"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) inspectFeatures(ctx context.Context, call bc.ModelEvidenceCall) bc.ModelEvidenceResult {
	if os.Getenv("SYSENG_ENABLE_FEATURE_LOOKUP") != "1" {
		return blocked(call.Scope, "feature lookup disabled by configuration")
	}
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return blocked(call.Scope, "feature lookup requires a complete exchange")
	}
	if call.FeatureSelection == nil || strings.TrimSpace(*call.FeatureSelection) == "" {
		return blocked(call.Scope, "feature selection is required")
	}
	key := *call.FeatureSelection
	root, err := a.snapshotRoot()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	entry, err := canonicalModelEntry(root, call.ModelEntry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	export, err := a.openModelAPI(ctx, root, entry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	features, err := export.projectFeatures(key)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	return bc.ModelEvidenceResult{Scope: call.Scope, Features: features, FeatureLookupComplete: new(true)}
}

func (export modelAPIExport) projectFeatures(key string) ([]bc.FeatureEvidence, error) {
	byID, err := export.featureIndex()
	if err != nil {
		return nil, err
	}
	var features []bc.FeatureEvidence
	for _, e := range export.elements {
		if e.IsLibraryElement || (e.Type != "ActionDefinition" && !strings.HasSuffix(e.Type, "ActionUsage")) {
			continue
		}
		if e.Name != key && e.QualifiedName != key {
			continue
		}
		if e.QualifiedName == "" {
			return nil, errors.New("missing qualified action identity")
		}
		actions, err := effectiveActions(e, byID)
		if err != nil {
			return nil, err
		}
		// Output declarations do not establish expected values or symptom relations.
		features = append(features, bc.FeatureEvidence{SelectionKey: key, Actions: actions, Gaps: []string{"expected outcomes not established", "symptom relations not established"}})
	}
	return features, nil
}

func effectiveActions(action apiElement, byID map[string]*apiElement) ([]string, error) {
	actions := []string{action.QualifiedName}
	seen := map[string]bool{action.ID: true}
	for _, ref := range action.EffectiveUsage {
		usage := byID[ref.ID]
		if usage == nil {
			return nil, errors.New("unresolved effective usage")
		}
		if usage.IsLibraryElement || !strings.HasSuffix(usage.Type, "ActionUsage") || seen[usage.ID] {
			continue
		}
		// Anonymous usages have no declared identity to report.
		if usage.Name == "" && usage.QualifiedName == "" {
			continue
		}
		if usage.QualifiedName == "" {
			return nil, errors.New("missing qualified usage identity")
		}
		seen[usage.ID] = true
		actions = append(actions, usage.QualifiedName)
	}
	return actions, nil
}

func (export modelAPIExport) featureIndex() (map[string]*apiElement, error) {
	byID := make(map[string]*apiElement, len(export.elements)+len(export.libraryReferences))
	for _, group := range [][]apiElement{export.elements, export.libraryReferences} {
		for i := range group {
			e := &group[i]
			if e.ID == "" || e.Type == "" || byID[e.ID] != nil {
				return nil, errors.New("invalid OpenSysML feature identity index")
			}
			byID[e.ID] = e
		}
	}
	return byID, nil
}
