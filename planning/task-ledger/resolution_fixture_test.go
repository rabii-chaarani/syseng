package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func (f *approvalFixture) encode(v any) string {
	b, err := json.Marshal(v)
	requireSubtaskSuccess(f.T, err)
	return string(b)
}
func (f *approvalFixture) prepare(id string) {
	f.id = id
	current := strings.Repeat("c", 64)
	rev := strings.Repeat("d", 40)
	tree := strings.Repeat("b", 64)
	task := taskView{ID: id, Outcome: "Observe " + id}
	criterion := fingerprint([]byte(task.Outcome))
	identity := fingerprint([]byte(id))
	marker := "required.managedVM.R2." + id
	key := "approved.managedVM.R2." + id

	f.criterion, f.identity, f.task = criterion, identity, task
	f.marker, f.key, f.current, f.rev, f.tree = marker, key, current, rev, tree
	f.path = filepath.Join(f.TempDir(), "result.json")
	f.hold = f.encode(map[string]string{"target": id, "identity": identity, "criterion": criterion, "model": current, "candidate": rev, "plan": tree, "status": "pending"})
}
func (f *approvalFixture) receipt(model string) string {
	id, criterion, rev, tree := f.id, f.criterion, f.rev, f.tree
	t, path, encode := f.T, f.path, f.encode
	obs := encode(map[string]string{"target": id, "criterion": criterion, "model": model, "source": rev, "boundary": "managed-read", "result": "pass", "observed": "verified actual version"})
	requireSubtaskSuccess(t, os.WriteFile(path, []byte(obs), 0600))
	return encode(map[string]any{"schema_version": 1, "phase": "resolution", "scope": map[string]string{"kind": "task", "id": id}, "source": map[string]string{"revision": rev, "tree_sha256": tree}, "model": map[string]any{"revision": rev, "sha256": model, "approved": true}, "resolution": map[string]any{"target": id, "method": "managed-read", "result": "pass", "claim": "verified version", "evidence": map[string]string{"path": path, "sha256": fingerprint([]byte(obs))}}})
}

func (f *approvalFixture) check(label, model string, want bool) {
	t, tx, task, receipt, snap := f.T, f.tx, f.task, f.receipt, f.snap
	t.Helper()
	err := checkReceipt(tx, task, "resolution", receipt(model), "", snap)
	if (err == nil) != want {
		t.Errorf("%s expected accepted=%v got %v", label, want, err)
	}
}
