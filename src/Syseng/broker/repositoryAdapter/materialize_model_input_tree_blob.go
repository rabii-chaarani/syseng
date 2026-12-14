package repositoryAdapter

import (
	"fmt"
)

func modelInputTreeBlob(path string, entry gitTreeEntry) ([]modelInputSource, error) {
	if entry.mode == "120000" {
		return symlinkModelInputEntry(path)
	}
	if entry.typeName != "blob" || (entry.mode != "100644" && entry.mode != "100755") {
		return nil, fmt.Errorf("unsupported committed Git entry in model source tree at %q", path)
	}
	if !isModelSysMLPath(path) {
		return nil, nil
	}
	return modelInputSourceEntry(path, entry)
}
