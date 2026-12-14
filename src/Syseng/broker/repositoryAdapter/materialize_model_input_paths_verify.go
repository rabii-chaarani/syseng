package repositoryAdapter

import (
	"os"
	"sort"
)

func verifyMaterializedPathIdentity(root *os.Root, sources []modelInputSource) error {
	expected, err := expectedMaterializedChildren(sources)
	if err != nil {
		return err
	}
	directories := make([]string, 0, len(expected))
	for directory := range expected {
		directories = append(directories, directory)
	}
	sort.Strings(directories)
	for _, directory := range directories {
		if err := verifyMaterializedDirectory(root, directory, expected[directory]); err != nil {
			return err
		}
	}
	return nil
}
