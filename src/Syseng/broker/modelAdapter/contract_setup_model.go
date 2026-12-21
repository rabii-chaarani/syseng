package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) contractSetupModelExport(ctx context.Context, call contracts.ModelEvidenceCall, root, entry string) ([]string, modelAPIExport, *contracts.ModelEvidenceResult) {
	sources, err := modelSources(root, entry)
	if err != nil {
		return nil, modelAPIExport{}, contractSetupBlocker(call.Scope, err)
	}
	sysml, err := a.pinnedSysML()
	if err != nil {
		return nil, modelAPIExport{}, contractSetupBlocker(call.Scope, err)
	}
	validation, err := validateContractSetupModel(ctx, root, sysml, sources)
	if err != nil {
		return nil, modelAPIExport{}, contractSetupBlocker(call.Scope, err)
	}
	if invalid := invalidContractSetupReceipt(call.Scope, entry, root, validation); invalid != nil {
		return nil, modelAPIExport{}, invalid
	}
	export, err := exportModelAPI(ctx, root, sysml, sources)
	if err != nil {
		return nil, modelAPIExport{}, contractSetupBlocker(call.Scope, err)
	}
	return sources, export, nil
}

func contractSetupBlocker(scope contracts.EvidenceScope, err error) *contracts.ModelEvidenceResult {
	result := blocked(scope, err.Error())
	return &result
}
