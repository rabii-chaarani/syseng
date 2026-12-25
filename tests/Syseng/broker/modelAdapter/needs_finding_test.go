package modeladapter_test

import (
	"os"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	ma "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

func TestNeedsSessionReportsOnlyReviewedNameConflictSites(t *testing.T) {
	root := t.TempDir()
	modelDir := filepath.Join(root, "model")
	if err := os.Mkdir(modelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	const path = "model/system_model.sysml"
	if err := os.WriteFile(filepath.Join(root, path), []byte("package Pump { part def Source; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	scope := bc.EvidenceScope{ProjectId: "fixture-project", SnapshotId: "snapshot-a"}
	adapter := ma.Adapter{Scope: scope, SnapshotRoot: root}
	draft := []bc.SourceFile{{Path: path, Contents: "package Pump { part def Motor; part def Motor; }\n"}}
	sites := map[string]ma.NeedsNameSite{
		"Pump__Motor": {Line: 1, Column: 25},
		"Pump___401":  {Line: 1, Column: 41},
	}
	open := adapter.NeedsSession(nil, sites)
	if session, err := open(t.Context(), nil, draft); err == nil {
		session.Close()
		t.Fatal("accepted proposed mappings without a verified inventory")
	}
}
