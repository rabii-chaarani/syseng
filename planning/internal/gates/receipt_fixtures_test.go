package gates

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func commonReceipt(phase, kind string) map[string]any {
	return map[string]any{
		"schema_version": 1, "phase": phase,
		"scope":  map[string]any{"kind": kind, "id": "ArtifactGeneration.UC05"},
		"source": map[string]any{"revision": strings.Repeat("a", 40), "tree_sha256": strings.Repeat("a", 64)},
		"model":  map[string]any{"revision": strings.Repeat("c", 40), "sha256": strings.Repeat("c", 64), "approved": true},
	}
}

func changeSource(receipt map[string]any) {
	receipt["source"] = map[string]any{"revision": strings.Repeat("b", 40), "tree_sha256": strings.Repeat("b", 64)}
}

func writeArtifact(t *testing.T, name, contents string) map[string]any {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write artifact fixture: %v", err)
	}
	digest := sha256.Sum256([]byte(contents))
	return map[string]any{"path": path, "sha256": hex.EncodeToString(digest[:])}
}

func encodeReceipt(t *testing.T, receipt map[string]any) string {
	t.Helper()
	contents, err := json.Marshal(receipt)
	if err != nil {
		t.Fatalf("encode receipt: %v", err)
	}
	return string(contents)
}

func cloneReceipt(t *testing.T, receipt map[string]any) map[string]any {
	t.Helper()
	encoded := encodeReceipt(t, receipt)
	var clone map[string]any
	if err := json.Unmarshal([]byte(encoded), &clone); err != nil {
		t.Fatalf("clone receipt: %v", err)
	}
	return clone
}
