package discovery

import (
	"strings"
	"testing"
)

func TestDiscoverWithoutManifestReturnsUnresolvedObligations(t *testing.T) {
	got, err := Discover([]Task{{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Unresolved == "" || !strings.Contains(got[0].Unresolved, "no model revision") {
		t.Fatalf("missing manifest did not block discovery: %#v", got)
	}
}

func TestDiscoverRejectsMalformedManifest(t *testing.T) {
	if _, err := Discover(nil, []byte(`{"model":`)); err == nil {
		t.Fatal("Discover accepted malformed manifest")
	}
}
