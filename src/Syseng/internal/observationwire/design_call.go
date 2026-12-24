package observationwire

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const DesignOperation = "syseng_design"

// DecodeOpeningDesignCall accepts the independently verifiable interview question paths.
func DecodeOpeningDesignCall(arguments json.RawMessage) (contracts.DesignCall, error) {
	if err := checkOpeningDesignFields(arguments); err != nil {
		return contracts.DesignCall{}, err
	}
	var request contracts.DesignCall
	if err := json.Unmarshal(arguments, &request); err != nil {
		return contracts.DesignCall{}, err
	}
	if err := validateOpeningDesignCall(request); err != nil {
		return contracts.DesignCall{}, err
	}
	return request, nil
}

func DesignFingerprint(request contracts.DesignCall) (string, error) {
	if err := validateOpeningDesignCall(request); err != nil {
		return "", err
	}
	return CatalogFingerprint(DesignOperation, request)
}

func NativeDesignFingerprint(call contracts.DesignCall) (string, error) {
	if call.Draft == nil {
		return DesignFingerprint(call)
	}
	raw, err := json.Marshal(call)
	if err != nil {
		return "", err
	}
	checked, err := DecodeNativeDesignCall(raw)
	if err != nil {
		return "", err
	}
	return CatalogFingerprint(DesignOperation, checked)
}
