//go:build syseng_codebasegraph && cgo

package main

import (
	"context"
	"testing"
)

func TestN1RefuseUninstalledEntries(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, name := range []string{"", "broker", "adapter", "controller", "engineer", "host", "bridge", "review"} {
		if err := n1Entry(t.Context(), name, nil); err == nil {
			t.Fatal("ambient role", name)
		}
		if err := n1Entry(ctx, name, nil); err == nil {
			t.Fatal("cancelled role", name)
		}
		if err := n1Entry(t.Context(), name, []string{"--approve"}); err == nil {
			t.Fatal("argument selection", name)
		}
	}
}
func TestN1BridgeChecksInstalledCodex(t *testing.T) {
	if _, err := n1CodexParent(); err == nil {
		t.Fatal("go-test child treated as enrolled Codex")
	}
}
