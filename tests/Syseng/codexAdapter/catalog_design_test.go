package codexAdapter_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCatalogDesignAdvertisesOnlySupportedOpeningFields(t *testing.T) {
	cs := catalogSession(t, true, "codex-cli", func(context.Context, any, string) (contracts.AgentAttempt, contracts.AgentDispatchPortPeer, error) {
		t.Error("listing tools must not bind an attempt")
		return contracts.AgentAttempt{}, contracts.AgentDispatchPortPeer{}, nil
	})
	list, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range list.Tools {
		if tool.Name != "syseng_design" {
			continue
		}
		body, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Required   []string
			Properties map[string]struct{ Required []string }
		}
		if err := json.Unmarshal(body, &schema); err != nil {
			t.Fatal(err)
		}
		if len(schema.Properties) != 2 || !slices.Contains(schema.Required, "problemInput") || !slices.Contains(schema.Properties["problemInput"].Required, "text") {
			t.Fatalf("schema does not match the opening-only design decoder: %v", schema)
		}
		if _, ok := schema.Properties["needsInput"]; !ok {
			t.Fatal("missing optional needsInput")
		}
		return
	}
	t.Fatal("missing design tool")
}
