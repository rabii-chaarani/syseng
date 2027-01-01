package designcontrol

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
)

func completePlanningDesign(t *testing.T, f *StandaloneFinal) {
	f.Check = func(context.Context, []bc.SourceFile, bool) ([]map[string]string, error) {
		return []map[string]string{{"result": "correct"}}, nil
	}
	f.Save = func(st.Checkpoint, st.Checkpoint) error { return nil }
	f.Prompt = func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
		if stage == "Final validation" {
			return "confirmed", nil
		}
		return "approved", nil
	}
	if phase, err := f.Review(t.Context()); err != nil {
		t.Fatalf("final: %s %v", phase, err)
	}
}
