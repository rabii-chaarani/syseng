package designcontrol

import (
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
)

func matchesDraft(id string, inputs []string, r st.Revision) bool {
	return slices.Equal(r.Inputs, inputs) && r.Fingerprint == designDigest([]any{id, r.Stage, inputs, r.Files})
}

func containsSourcePath(files []bc.SourceFile, path string) bool {
	return slices.ContainsFunc(files, func(f bc.SourceFile) bool { return strings.EqualFold(f.Path, path) })
}

func verifiedStandaloneHistory(id string, rows []st.Revision) bool {
	if len(rows) == 0 {
		return false
	}
	stages := st.StagesFor(rows[0])
	inputs, _, ok := standalonePrefix(id, rows, stages)
	return ok && len(inputs) == len(stages)-1
}

// Records checks scope and parent links. Rebuild the exact ordered inputs and
// source bytes once, preserving the nil first input used in fingerprints.
func standalonePrefix(id string, rows []st.Revision, stages []string) (inputs []string, files []bc.SourceFile, ok bool) {
	offers := make(map[string]bool)
	valid := true
	workspace := len(rows) > 0 && rows[0].PolicyRevision != ""
	for _, r := range rows {
		if r.Status != "approved" {
			continue
		}
		if len(inputs) >= len(stages)-1 {
			return nil, nil, false
		}
		automatic := r.Reviewer == "automatic" && r.PolicyRevision != ""
		valid = valid && r.Stage == stages[len(inputs)] && (r.PolicyRevision != "") == workspace &&
			(r.Reviewer == "local-engineer" || automatic) && r.Offer != "" && !offers[r.Offer] &&
			matchesDraft(id, inputs, r)
		for _, file := range r.Files {
			valid = valid && !containsSourcePath(files, file.Path)
			files = append(files, file)
		}
		offers[r.Offer] = true
		inputs = append(inputs, r.ID)
	}
	// The grouped pilot defers the prefix audit until final validation.
	if len(inputs) == len(stages)-1 {
		return inputs, files, valid && rows[len(rows)-1].Status == "approved"
	}
	return inputs, files, valid || !workspace
}

func workspaceFiles(design string, rows []st.Revision) ([]bc.SourceFile, error) {
	var files []bc.SourceFile
	var inputs []string
	for i, r := range rows {
		if r.Status != "approved" && i != len(rows)-1 {
			continue
		}
		if !matchesDraft(design, inputs, r) {
			return nil, errStandalone
		}
		files = append(files, r.Files...)
		inputs = append(inputs, r.ID)
	}
	return files, nil
}
