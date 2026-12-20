package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func discoveryTestManifest(t *testing.T, model string, cases ...map[string]any) []byte {
	t.Helper()
	files := make(map[string]string, len(cases))
	for _, record := range cases {
		if path, ok := record["path"].([]string); ok {
			files[strings.Join(path, "/")] = strings.Repeat("a", 64)
		}
	}
	data, err := json.Marshal(map[string]any{
		"model": model, "nativeReplay": true, "files": files, "verification": cases,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func taskRecordFixture(t *testing.T, fields map[string]any) *taskRecord {
	t.Helper()
	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jsonObject(data)
	if err != nil {
		t.Fatal(err)
	}
	return &taskRecord{fields: decoded}
}
