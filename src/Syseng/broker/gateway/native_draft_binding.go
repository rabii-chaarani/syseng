package gateway

import (
	"encoding/json"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (p *SourcePublication) boundDraft(call api.DesignCall) (api.DesignCall, error) {
	a := p.authority
	raw, err := json.Marshal(call)
	if err != nil {
		return api.DesignCall{}, errNativeDraft
	}
	frozen, err := observationwire.DecodeNativeDesignCall(raw)
	if err != nil || frozen.Draft == nil {
		return api.DesignCall{}, errNativeDraft
	}
	fp, err := observationwire.CatalogFingerprint(observationwire.DesignOperation, frozen)
	if err != nil || !a.draft || a.attempt.RequestFingerprint == nil || *a.attempt.RequestFingerprint != fp || a.used.Load() || !a.firstStarted.CompareAndSwap(false, true) {
		return api.DesignCall{}, errNativeDraft
	}

	return frozen, nil
}
