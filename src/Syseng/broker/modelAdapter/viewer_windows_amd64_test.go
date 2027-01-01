package modeladapter

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Run the converter directly on the repository fixture so a worker failure
// is diagnosable without disclosing private native errors in the browser.
func TestWindowsViewerSnapshot(t *testing.T) {
	if os.Getenv("SYSENG_TEST_FULL_IMPORT") != "1" {
		t.Skip("requires native workspace qualification")
	}
	t.Setenv("SYSENG_ENABLE_WINDOWS_WORKER", "1")
	tool, err := (Adapter{SysML: "sysml"}).pinnedSysML()
	if err != nil {
		t.Fatal(err)
	}
	root := os.DirFS("../../../..")
	var files []bc.SourceFile
	err = fs.WalkDir(root, "model", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".sysml") {
			return nil
		}
		data, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		files = append(files, bc.SourceFile{Path: path, Contents: string(data)})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Validating %d sources", len(files))
	rows, err := readDraftExport(t.Context(), "", tool, nil, files, readViewerElements)
	if err != nil {
		t.Fatalf("native export: %.1000s", err.Error())
	}
	if len(rows) == 0 {
		t.Fatal("empty model export")
	}
}
