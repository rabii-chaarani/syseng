package modeladapter

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Only the first result represents a read failure of the verified entry.
func readConfinedSelectionFile(root, entry string, expected sourceSelectionFiles) (error, error) {
	snapshot, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer snapshot.Close()
	if !selectionRootMatches(snapshot, expected.root) {
		return nil, errors.New("opened model source root differs from the verified root")
	}
	return readSelectionWithinRoot(snapshot, root, entry, expected)
}

func readSelectionWithinRoot(snapshot *os.Root, root, entry string, expected sourceSelectionFiles) (error, error) {
	relative := filepath.FromSlash(entry)
	parent, err := snapshot.OpenRoot(filepath.Dir(relative))
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	if !selectionRootMatches(parent, expected.parent) {
		return nil, errors.New("opened model source parent differs from the verified directory")
	}
	file, err := parent.Open(filepath.Base(relative))
	if err != nil {
		return confinedSelectionOpenFailure(filepath.Join(root, relative), err)
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil || !actual.Mode().IsRegular() || !sameSelectionIdentity(expected.entry, actual) {
		return nil, errors.New("opened model source differs from the verified entry")
	}
	_, readErr := io.Copy(io.Discard, file)
	return readErr, nil
}
