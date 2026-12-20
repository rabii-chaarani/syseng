package repositoryAdapter

import (
	"bytes"
	"errors"
)

func parseGitTreeEntry(record []byte) (gitTreeEntry, error) {
	header, name, found := bytes.Cut(record, []byte{'\t'})
	if !found {
		return gitTreeEntry{}, errors.New("malformed Git tree entry")
	}
	fields := bytes.Fields(header)
	if len(fields) != 3 {
		return gitTreeEntry{}, errors.New("malformed Git tree entry")
	}
	return gitTreeEntry{mode: string(fields[0]), typeName: string(fields[1]), objectID: string(fields[2]), name: name}, nil
}
