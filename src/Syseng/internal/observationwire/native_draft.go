package observationwire

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"os"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var errNativeDraft = errors.New("invalid native draft proposal")

func DecodeNativeDesignCall(raw json.RawMessage) (contracts.DesignCall, error) {
	if NativeDraftEnabled() && os.Getenv("SYSENG_ENABLE_STANDALONE_DESIGN") == "1" {
		return contracts.DesignCall{}, errNativeDraft
	}
	if !NativeDraftEnabled() && !StandaloneDesignEnabled() {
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
	if StandaloneDesignEnabled() {
		for _, file := range call.Draft.Files {
			if strings.ContainsRune(file.Contents, 0) {
				return empty, errNativeDraft
			}
		}
		opening := call
		opening.Draft = nil
		if opening.NeedsInput == nil || validateOpeningDesignCall(opening) != nil {
			return empty, errNativeDraft
		}
	}
	if err := checkDraftPaths(call); err != nil {
		return empty, err
	}
	return call, nil
}
