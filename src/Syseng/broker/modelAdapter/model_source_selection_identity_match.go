package modeladapter

import "os"

func sameSelectionIdentity(before, after os.FileInfo) bool {
	return os.SameFile(before, after) && before.Mode() == after.Mode()
}

func sameSourceSelection(before, after sourceSelectionFiles) bool {
	return sameSelectionIdentity(before.root, after.root) && sameSelectionIdentity(before.parent, after.parent) &&
		sameSelectionIdentity(before.entry, after.entry) && before.entry.Size() == after.entry.Size() &&
		before.entry.ModTime().Equal(after.entry.ModTime())
}

func selectionRootMatches(root *os.Root, expected os.FileInfo) bool {
	directory, err := root.Stat(".")
	return err == nil && sameSelectionIdentity(expected, directory)
}
