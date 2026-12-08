package repositoryAdapter

import (
	"bytes"
	"errors"
	"fmt"
)

func parseModelGitTree(data []byte, objectFormat string) ([]gitTreeEntry, error) {
	var entries []gitTreeEntry
	seen := make(map[string]struct{})
	for _, record := range bytes.Split(data, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		entry, err := parseGitTreeEntry(record)
		if err != nil || !validModelTreeName(entry.name) || !validGitObjectID(entry.objectID, objectFormat) {
			return nil, errors.New("malformed committed Git tree entry")
		}
		name := string(entry.name)
		if _, duplicate := seen[name]; duplicate {
			return nil, fmt.Errorf("duplicate committed Git tree entry %q", name)
		}
		seen[name] = struct{}{}
		if err := validateModelTreeEntry(entry); err != nil {
			return nil, fmt.Errorf("invalid committed Git tree entry %q: %w", name, err)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func validModelTreeName(name []byte) bool {
	return len(name) > 0 && !bytes.ContainsAny(name, "/\x00")
}
