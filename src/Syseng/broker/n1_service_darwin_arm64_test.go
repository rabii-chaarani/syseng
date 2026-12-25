//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"testing"
)

func TestN1NoUninstalledService(t *testing.T) {
	if ServeN1Enrollment(t.Context(), nil) == nil {
		t.Fatal("empty service issued enrollment")
	}
	if ServeN1Readback(t.Context(), nil) == nil {
		t.Fatal("missing listener exposed status")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if ServeN1Enrollment(ctx, nil) == nil {
		t.Fatal("cancelled service entered")
	}
}
