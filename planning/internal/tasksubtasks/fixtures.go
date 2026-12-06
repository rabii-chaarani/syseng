// Keep a concrete fixture path only when an existing typed test descriptor
// identifies its case. Legacy strings are retained in the original task
// evidence, where they can be interpreted with the full parent context.
package tasksubtasks

import "encoding/json"

type fixtureReference struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

// fixturePaths accepts typed members even in earlier mixed fixture arrays.
func fixturePaths(raw json.RawMessage) map[string]string {
	var tests []json.RawMessage
	if json.Unmarshal(raw, &tests) != nil {
		return nil
	}
	paths := make(map[string]string, len(tests))
	for _, candidate := range tests {
		var test fixtureReference
		if json.Unmarshal(candidate, &test) == nil && test.ID != "" && test.Path != "" {
			paths[test.ID] = test.Path
		}
	}
	return paths
}
