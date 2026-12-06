package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
)

// taskSubtasksDigest binds the stored bytes to the ledger's provenance pins.
// Sorting by parent makes table row order independent of the digest.
func taskSubtasksDigest(pins map[string]string, entries []taskSubtasksEntry) (string, error) {
	groups := append([]taskSubtasksEntry(nil), entries...)
	sort.Slice(groups, func(left, right int) bool { return groups[left].TaskID < groups[right].TaskID })
	content, err := json.Marshal(struct {
		Pins   map[string]string   `json:"pins"`
		Groups []taskSubtasksEntry `json:"groups"`
	}{Pins: pins, Groups: groups})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:]), nil
}

// validTaskSubtasksDigest rejects corrupt metadata before comparing it with
// a newly computed digest from the stored groups.
func validTaskSubtasksDigest(digest string) bool {
	if len(digest) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(digest)
	return err == nil
}
