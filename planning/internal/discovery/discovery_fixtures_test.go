package discovery

import (
	"encoding/json"
	"strings"
	"testing"
)

func discoveryManifest(t *testing.T, verification ...map[string]any) []byte {
	t.Helper()
	files := make(map[string]string, len(verification))
	for _, record := range verification {
		if path, ok := record["path"].([]string); ok {
			files[strings.Join(path, "/")] = strings.Repeat("a", 64)
		}
	}
	data, err := json.Marshal(map[string]any{
		"model":        "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"nativeReplay": true,
		"files":        files,
		"verification": verification,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func verificationFixture(id, model, procedure, path, requirement string) map[string]any {
	return map[string]any{
		"id": id, "model": model, "owner": []string{"Syseng", "broker", "planning"},
		"path": strings.Split(path, "/"), "procedure": procedure, "requirements": []string{requirement}, "goTestPassed": true,
	}
}

func obligationIDs(obligations []Obligation) []string {
	ids := make([]string, len(obligations))
	for index, obligation := range obligations {
		ids[index] = obligation.ID
	}
	return ids
}

func findObligation(t *testing.T, obligations []Obligation, id string) Obligation {
	t.Helper()
	for _, obligation := range obligations {
		if obligation.ID == id {
			return obligation
		}
	}
	t.Fatalf("obligations = %#v, want %s", obligations, id)
	return Obligation{}
}
