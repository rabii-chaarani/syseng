package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolutionSurvivesReleaseAndPreservesOwner(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	execLedgerFixture(t, path, "UPDATE tasks SET state='blocked',agent='owner',detail='Missing verified admission' WHERE id='Other.red'")
	migrate(t, path, root)
	mustManage(t, path, "release", "Other.red", "--agent", "owner")
	mustReject(t, path, "Resolve.", "claim", "Other.red", "--agent", "owner")
	pending := showReconciledTask(t, path, "Other.red").Waiting
	if len(pending) != 1 {
		t.Fatal(pending)
	}

	mustManage(t, path, "claim", pending[0], "--agent", "resolver")
	mustReject(t, path, "", "complete", pending[0], "--agent", "resolver", "--evidence", "pass")
	proof, file := admissionResolutionProof(t, path, root, pending[0])
	mustManage(t, path, "complete", pending[0], "--agent", "resolver", "--evidence", proof)
	mustManage(t, path, "claim", "Other.red", "--agent", "owner")
	requireSubtaskSuccess(t, os.WriteFile(file, []byte("wrong"), 0600))
	mustReject(t, path, "", "resume", "Other.red", "--agent", "owner")
	view := showReconciledTask(t, path, "Other.red")
	if !view.Suspended || view.Agent == nil || *view.Agent != "owner" {
		t.Fatalf("claim was lost: %+v", view)
	}
}

func admissionResolutionProof(t *testing.T, path, root, target string) (string, string) {
	t.Helper()
	s, err := capture(root)
	requireSubtaskSuccess(t, err)
	file := filepath.Join(t.TempDir(), "observation")
	outcome := showReconciledTask(t, path, target).Outcome
	observation, err := json.Marshal(map[string]string{
		"target": target, "criterion": fingerprint([]byte(outcome)), "source": hashValue(s.Files), "model": s.Model,
		"observed": "verified admission", "boundary": "actual observation", "result": "pass",
	})
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, os.WriteFile(file, observation, 0600))
	proof := map[string]any{
		"schema_version": 1, "phase": "resolution", "scope": map[string]string{"kind": "task", "id": target},
		"source": map[string]string{"revision": hashValue(s.Files), "tree_sha256": hashValue(s.Files)},
		"model":  map[string]any{"revision": strings.Repeat("b", 40), "sha256": s.Model, "approved": true},
		"resolution": map[string]any{"target": target, "method": "actual observation", "result": "pass",
			"claim": "verified admission", "evidence": map[string]string{"path": file, "sha256": fingerprint(observation)}},
	}
	raw, err := json.Marshal(proof)
	requireSubtaskSuccess(t, err)
	return string(raw), file
}
