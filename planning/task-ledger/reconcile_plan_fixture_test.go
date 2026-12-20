package main

import (
	"os"
	"path/filepath"
	"testing"
)

func testPlanRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"model", "src", "tests", "planning/internal", "planning/tdd-plan", "planning/task-ledger"} {
		requireSubtaskSuccess(t, os.MkdirAll(filepath.Join(root, dir), 0700))
	}
	for name, text := range map[string]string{"model/entry.sysml": "package Test;", "go.mod": "module test", "go.sum": "", ".opensysml-go.json": `{"model":"a67b262db77696816f02d201a3c8e1ecda8071a03392f567145e5607bb805f66","verification":[],"traces":[],"actionBindings":[]}`} {
		requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, name), []byte(text), 0600))
	}
	return root
}

func preview(t *testing.T, path, root string) planReport {
	t.Helper()
	return mustManage(t, path, "audit", "--root", root).(planReport)
}

func setTestApproval(t *testing.T, path, root string) {
	t.Helper()
	s, err := capture(root)
	requireSubtaskSuccess(t, err)
	execLedgerFixture(t, path, "UPDATE metadata SET value=? WHERE name='model_revision'", s.Model)
}

func migrate(t *testing.T, path, root string) planReport {
	t.Helper()
	setTestApproval(t, path, root)
	initial := preview(t, path, root)
	result := mustManage(t, path, "reconcile", "--root", root, "--expect", initial.Revision).(planReport)
	if hashValue(initial) != hashValue(result) {
		t.Fatal("migration differed from preview")
	}
	return result
}
