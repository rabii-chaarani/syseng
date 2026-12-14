package repositoryAdapter

import (
	"bytes"
)

func findGitTreeEntry(tree []byte, name string) (gitTreeEntry, bool, error) {
	for _, record := range bytes.Split(tree, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		entry, err := parseGitTreeEntry(record)
		if err != nil {
			return gitTreeEntry{}, false, err
		}
		if bytes.Equal(entry.name, []byte(name)) {
			return entry, true, nil
		}
	}
	return gitTreeEntry{}, false, nil
}

func isGitTreeEntry(entry gitTreeEntry) bool {
	return entry.typeName == "tree" && (entry.mode == "040000" || entry.mode == "40000")
}
