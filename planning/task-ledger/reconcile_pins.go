package main

import (
	"fmt"
	"strings"
)

func approvalPins(approved snapshot, pin, baseline string) (map[string]string, error) {
	if approved.Model == pin && approved.ManifestModel != pin {
		return nil, fmt.Errorf("approved manifest model does not match approved files")
	}
	if err := verifyGeneratedMembers(approved); err != nil {
		return nil, err
	}
	files := map[string]string{"baseline": baseline, "revision": pin, "manifest": approved.Files[".opensysml-go.json"], "inventory": string(approved.Manifest)}
	if approved.Model == pin {
		for k, v := range approved.Files {
			if strings.HasPrefix(k, "model/") && strings.HasSuffix(k, ".sysml") {
				files[k] = v
			}
		}
	}
	return files, nil
}
