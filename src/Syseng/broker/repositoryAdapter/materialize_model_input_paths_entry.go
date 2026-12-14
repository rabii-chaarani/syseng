package repositoryAdapter

import (
	"fmt"
	"io/fs"
	"os"
)

func verifyMaterializedEntry(root *os.Root, directory string, entry fs.DirEntry, expected map[string]modelInputChild) (fs.FileInfo, error) {
	want, found := expected[entry.Name()]
	if !found {
		return nil, fmt.Errorf("materialized directory %q has unexpected actual spelling %q", directory, entry.Name())
	}
	name := entry.Name()
	if directory != "." {
		name = directory + "/" + name
	}
	info, err := root.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("inspect materialized path %q: %w", name, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || (want.directory && !info.IsDir()) || (!want.directory && !info.Mode().IsRegular()) {
		return nil, fmt.Errorf("materialized path %q has an unexpected type", name)
	}
	return info, nil
}
