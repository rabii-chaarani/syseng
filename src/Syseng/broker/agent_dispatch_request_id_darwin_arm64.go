//go:build darwin && arm64

package broker

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

func validUnixAgentSessionID(session string) bool {
	return utf8.ValidString(session) && strings.TrimSpace(session) != ""
}

func scopedUnixAgentRequestID(session string, raw json.RawMessage) (string, error) {
	var id any = new(int64)
	if len(raw) > 0 && raw[0] == '"' {
		id = new(string)
	}
	if err := json.Unmarshal(raw, id); err != nil {
		return "", errors.New("invalid native dispatch request ID")
	}
	// The SDK sender uses the JSON spelling of its typed ID. Preserving this
	// canonical spelling also keeps a numeric ID distinct from a string ID.
	canonical, err := json.Marshal(id)
	if err != nil || !bytes.Equal(canonical, raw) {
		return "", errors.New("invalid native dispatch request ID")
	}
	framed, err := json.Marshal([2]string{session, string(canonical)})
	return string(framed), err
}
