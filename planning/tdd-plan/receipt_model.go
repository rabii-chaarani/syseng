// Keep this projection scoped to task trace metadata. The receipt record
// references the same model definitions as the contributing source rows.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Platform trace order comes first; UC02 owner refs follow in their original order.
// Deduplicate by raw JSON value so existing qualification references remain byte-stable.
// The platform reference carries the target identity; Planning.UC02 carries case ownership.
// If no owner is present, preserve the platform-only trace instead of inventing a model link.
// An omitted legacy model array is treated as empty, while malformed arrays remain an error.
// Raw values are retained so normalization cannot alter qualified model identity.
// The returned union stays stable when the same ref occurs in both source tasks.
// nativeModelTrace keeps platform refs first and adds unique Planning.UC02 refs.
func nativeModelTrace(platform, owner *taskRecord) ([]json.RawMessage, error) {
	model, err := modelValues(platform)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(model))
	for _, value := range model {
		seen[string(bytes.TrimSpace(value))] = true
	}
	if owner == nil || len(owner.fields["model"]) == 0 {
		return model, nil
	}
	ownerModel, err := modelValues(owner)
	if err != nil {
		return nil, fmt.Errorf("Planning.UC02 model trace must be an array")
	}
	for _, value := range ownerModel {
		key := string(bytes.TrimSpace(value))
		if !seen[key] {
			model = append(model, value)
			seen[key] = true
		}
	}
	return model, nil
}

// modelValues treats an omitted legacy trace as empty.
// This is needed for older architecture rows that do not yet export model references.
func modelValues(task *taskRecord) ([]json.RawMessage, error) {
	if len(task.fields["model"]) == 0 {
		return []json.RawMessage{}, nil
	}
	return rawArray(task.fields["model"])
}
