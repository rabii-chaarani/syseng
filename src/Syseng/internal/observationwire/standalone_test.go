package observationwire

import (
	"encoding/json"
	"testing"
)

func TestStandaloneDesignWire(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "")
	t.Setenv("SYSENG_ENABLE_STANDALONE_DESIGN", "")
	input := []byte(`{"problemInput":{"text":"trace"},"needsInput":{"problemContext":"debug","affectedStakeholders":["developer"],"desiredOutcomes":["trace"],"rationale":["trust"]},"draft":{"stageName":"Needs","baseRevision":"new","files":[{"path":"Needs.sysml","contents":"package Needs {}"}]}}`)
	if _, e := DecodeNativeDesignCall(input); e == nil {
		t.Fatal("standalone enabled by default")
	}
	t.Setenv("SYSENG_ENABLE_STANDALONE_DESIGN", "1")
	got, e := DecodeNativeDesignCall(input)
	if e != nil || got.Draft == nil {
		t.Fatal("standalone draft rejected", e)
	}
	hash, e := NativeDesignFingerprint(got)
	if e != nil {
		t.Fatal(e)
	}
	original := got.Draft.Files[0].Contents
	got.Draft.Files[0].Contents = "package Start {} /* \x00 */ package Hidden {}"
	if _, err := NativeDesignFingerprint(got); err == nil {
		t.Fatal("accepted a NUL-truncated review")
	}
	got.Draft.Files[0].Contents = original + " "
	if second, e := NativeDesignFingerprint(got); e != nil || second == hash {
		t.Fatal("lost exact bytes")
	}
	got.ProblemInput = nil
	raw, _ := json.Marshal(got)
	if _, e = DecodeNativeDesignCall(raw); e == nil {
		t.Fatal("unbound draft accepted")
	}
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "1")
	if _, e = DecodeNativeDesignCall(input); e == nil {
		t.Fatal("ambiguous profile accepted")
	}

}
