package repositoryAdapter

import (
	"bytes"
	"encoding/hex"
	"errors"
)

func validGitObjectID(objectID, format string) bool {
	length := 0
	switch format {
	case "sha1":
		length = 40
	case "sha256":
		length = 64
	default:
		return false
	}
	if len(objectID) != length {
		return false
	}
	_, err := hex.DecodeString(objectID)
	return err == nil
}

func commitTreeID(commit []byte, objectFormat string) (string, error) {
	header, _, found := bytes.Cut(commit, []byte{'\n'})
	treeID, isTree := bytes.CutPrefix(header, []byte("tree "))
	if !found || !isTree || !validGitObjectID(string(treeID), objectFormat) {
		return "", errors.New("registered Git commit has no valid root tree")
	}
	return string(treeID), nil
}
