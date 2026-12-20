package main

import (
	"encoding/json"
)

func manifestMatches(s snapshot) bool {
	if verifyGeneratedMembers(s) != nil || s.ManifestModel != s.Approved["revision"] {
		return false
	}
	return s.Files[".opensysml-go.json"] == s.Approved["manifest"] || sameCaseRoster(s.Manifest, []byte(s.Approved["inventory"]))
}
func sameCaseRoster(left, right []byte) bool {
	var a, b struct {
		Verification []json.RawMessage
		Model        string
		NativeReplay bool
	}
	if json.Unmarshal(left, &a) != nil || json.Unmarshal(right, &b) != nil || len(a.Verification) == 0 {
		return false
	}
	return hashValue(a) == hashValue(b)
}
