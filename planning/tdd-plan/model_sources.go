// Discover model files in the same component-wise order as the Python
// scaffold. WalkDir visits a directory's entries in lexical order and
// descends before processing the next sibling. In particular, a source
// inside model/phase precedes the sibling model/phase.sysml. Sorting the
// full slash-delimited paths afterwards would reverse that pair and
// invalidate the pin for unchanged source files.
package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

func modelSources(root string) ([]string, error) {
	var sources []string
	err := filepath.WalkDir(filepath.Join(root, "model"), func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && filepath.Ext(path) == ".sysml" {
			sources = append(sources, path)
		}
		return nil
	})
	if err == nil && len(sources) == 0 {
		err = fmt.Errorf("no SysML source files found")
	}
	return sources, err
}
