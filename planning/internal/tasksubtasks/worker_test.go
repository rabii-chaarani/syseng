package tasksubtasks

import (
	"slices"
	"testing"
)

// Worker confinement and lifetime provide separate assertions under the same
// native parent. The child identity persists across model-pinned generations.
func TestNativeWorkerSubtasks(t *testing.T) {
	const worker = "WindowsX64.worker"
	groups := generateExample(t, Source{ID: worker, Phase: "green"},
		Source{ID: worker + ".red", Phase: "red", ImplementationTask: worker})
	green := groups[worker]
	if len(green) != 2 || green[0].ID != worker+".writeScope" || green[1].ID != worker+".jobLifecycle" {
		t.Fatalf("unexpected worker scope: %+v", green)
	}
	if !slices.Equal(green[1].Prerequisites, []string{worker + ".jobLifecycle.red"}) {
		t.Fatalf("worker cancellation lost its Red prerequisite: %+v", green[1])
	}
}
