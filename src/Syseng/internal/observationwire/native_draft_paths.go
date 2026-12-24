package observationwire

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"io/fs"
	"strings"
)

func checkDraftPaths(call contracts.DesignCall) error {
	if strings.TrimSpace(call.Draft.StageName) == "" || strings.TrimSpace(call.Draft.BaseRevision) == "" {
		return errNativeDraft
	}
	seen := map[string]bool{}
	for _, f := range call.Draft.Files {
		if !fs.ValidPath(f.Path) || strings.TrimSpace(f.Path) == "" || f.Path == "." || strings.ContainsAny(f.Path, "\\\x00") || seen[f.Path] {
			return errNativeDraft
		}
		seen[f.Path] = true
	}

	return nil
}
