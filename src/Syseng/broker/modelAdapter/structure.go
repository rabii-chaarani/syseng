package modeladapter

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) inspectStructure(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	if err := validateStructureRequest(ctx, call); err != nil {
		return blocked(call.Scope, err.Error())
	}
	root, entry, err := canonicalStructureEntry(a, call.ModelEntry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	export, err := a.openModelAPI(ctx, root, entry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	model, err := export.projectSubmittedStructure()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if ctx.Err() != nil {
		return blocked(call.Scope, "component structure inspection was canceled")
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, SubmittedModel: &model}
}

func validateStructureRequest(ctx context.Context, call contracts.ModelEvidenceCall) error {
	if os.Getenv(artifactSetupFlag) != "1" {
		return errors.New("component structure inspection disabled by configuration")
	}
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return errors.New("component structure inspection requires a complete exchange")
	}
	if ctx.Err() != nil {
		return errors.New("component structure inspection was canceled")
	}
	return nil
}

func canonicalStructureEntry(adapter Adapter, value string) (string, string, error) {
	root, err := adapter.snapshotRoot()
	if err != nil {
		return "", "", err
	}
	entry, err := canonicalModelEntry(root, value)
	if err != nil {
		return "", "", err
	}
	if entry != value {
		return "", "", errors.New("component structure model entry is not canonical")
	}
	return root, entry, nil
}
