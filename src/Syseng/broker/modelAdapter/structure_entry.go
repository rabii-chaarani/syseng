package modeladapter

import "errors"

func canonicalStructureEntry(adapter Adapter, value string) (string, string, error) {
	root, err := adapter.snapshotRoot()
	if err != nil {
		return "", "", err
	}
	entry, err := canonicalModelEntry(root, value)
	if err != nil {
		return "", "", err
	}
	if entry != value {
		return "", "", errors.New("component structure model entry is not canonical")
	}
	return root, entry, nil
}
