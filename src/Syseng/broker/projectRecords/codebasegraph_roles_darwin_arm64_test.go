//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"testing"
)

func TestN1NoAmbientInstaller(t *testing.T) {
	if _, err := AcceptN1Commission(t.Context()); err == nil {
		t.Fatal("ambient process obtained installer authority")
	}
	if grant, err := SuperviseN1Enrollment(t.Context(), nil, 0); err == nil || grant != nil {
		t.Fatal("missing private handoff accepted")
	}
	if _, err := CurrentN1Receipt(t.Context()); err == nil {
		t.Fatal("ambient process read protected status")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := AcceptN1Commission(ctx); err == nil {
		t.Fatal("cancelled handoff")
	}
}
