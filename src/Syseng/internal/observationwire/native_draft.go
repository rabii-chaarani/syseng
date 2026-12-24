package observationwire

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var errNativeDraft = errors.New("invalid native draft proposal")

func DecodeNativeDesignCall(raw json.RawMessage) (contracts.DesignCall, error) {
	if !NativeDraftEnabled() {
		return DecodeOpeningDesignCall(raw)
	}
	var empty contracts.DesignCall
	if !jsontext.Value(raw).IsValid() || !ValidJSONUnicode(raw) {
		return empty, errNativeDraft
	}
	request, err := draftTool().decode(raw)
	if err != nil {
		return empty, errNativeDraft
	}
	call := request.(contracts.DesignCall)
	if call.Draft == nil {
		return DecodeOpeningDesignCall(raw)
	}
	if err := checkDraftPaths(call); err != nil {
		return empty, err
	}
	return call, nil
}
