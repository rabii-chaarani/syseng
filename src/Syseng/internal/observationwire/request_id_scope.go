package observationwire

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

func ValidSessionID(session string) bool {
	return utf8.ValidString(session) && strings.TrimSpace(session) != ""
}

func ScopeSessionRequestID(session string, id any) (string, error) {
	if !ValidSessionID(session) {
		return "", errors.New("invalid native agent session ID")
	}
	canonical, err := marshalTypedRequestID(id)
	if err != nil {
		return "", err
	}
	framed, err := json.Marshal([2]string{session, string(canonical)})
	return string(framed), err
}

func marshalTypedRequestID(id any) ([]byte, error) {
	switch value := id.(type) {
	case int64:
		return json.Marshal(value)
	case string:
		if !utf8.ValidString(value) {
			return nil, errInvalidRequestID
		}
		return json.Marshal(value)
	default:
		return nil, errInvalidRequestID
	}
}

// MatchesSession checks the session frame shared by both native channels.
func MatchesSession(session, attempt string) bool {
	var parts []string
	return ValidSessionID(session) && json.Unmarshal([]byte(attempt), &parts) == nil &&
		len(parts) == 2 && parts[0] == session && parts[1] != ""
}
