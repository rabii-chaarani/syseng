package observationwire

import "testing"

func TestNativeDraftRejectsInvalidIdentity(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "1")
	for _, raw := range []string{
		`{"draft":{"stageName":"\u00a0","baseRevision":"v","files":[{"path":"m","contents":""}]}}`,
		`{"draft":{"stageName":"Needs","baseRevision":"\u00a0","files":[{"path":"m","contents":""}]}}`,
		`{"draft":{"stageName":"Needs","stageName":"A","baseRevision":"v","files":[{"path":"m","contents":""}]}}`,
		`{"draft":{"stageName":"Needs","baseRevision":"v","files":[{"path":"../m","contents":"x"}]}}`,
		`{"draft":{"stageName":"Needs","baseRevision":"v","files":[{"path":"m","contents":null}]}}`,
	} {
		if _, err := DecodeNativeDesignCall([]byte(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
