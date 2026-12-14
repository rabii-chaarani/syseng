package discovery

import (
	"fmt"
	"sort"
)

type verificationIndex struct {
	byCase map[string]verificationRecord
	byPath map[string][]string
}

func indexVerification(records []verificationRecord) (verificationIndex, error) {
	indexed := make(map[string]verificationRecord, len(records))
	paths := make(map[string][]string, len(records))
	for _, record := range records {
		if record.ID == "" {
			return verificationIndex{}, fmt.Errorf("generated manifest has a verification case with no ID")
		}
		if _, exists := indexed[record.ID]; exists {
			return verificationIndex{}, fmt.Errorf("generated manifest has duplicate verification case %s", record.ID)
		}
		indexed[record.ID] = record
		if path := joinedPath(record.Path); path != "" {
			paths[path] = append(paths[path], record.ID)
		}
	}
	for path := range paths {
		sort.Strings(paths[path])
	}
	return verificationIndex{byCase: indexed, byPath: paths}, nil
}
