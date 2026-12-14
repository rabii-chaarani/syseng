package repositoryAdapter

import "errors"

func validateModelTreeEntry(entry gitTreeEntry) error {
	switch entry.typeName {
	case "tree":
		if !isGitTreeEntry(entry) {
			return errors.New("tree mode does not match its object type")
		}
	case "blob":
		if entry.mode != "100644" && entry.mode != "100755" && entry.mode != "120000" {
			return errors.New("blob mode is unsupported")
		}
	case "commit":
		if entry.mode != "160000" {
			return errors.New("commit mode does not identify a Gitlink")
		}
	default:
		return errors.New("Git tree entry object type is unsupported")
	}
	return nil
}
