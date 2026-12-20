package observationwire

import "encoding/json"

func ScopeRawSessionRequestID(session string, raw json.RawMessage) (string, error) {
	id, err := DecodeCanonicalRequestID(raw)
	if err != nil {
		return "", err
	}
	return ScopeSessionRequestID(session, id)
}
