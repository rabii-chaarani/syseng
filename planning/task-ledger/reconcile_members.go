package main

import (
	"encoding/json"
	"fmt"
)

func verifyGeneratedMembers(s snapshot) error {
	var manifest struct{ Files map[string]string }
	if err := json.Unmarshal(s.Manifest, &manifest); err != nil {
		return err
	}
	for path, hash := range manifest.Files {
		if hash == "" || s.Files[path] != hash {
			return fmt.Errorf("generated member missing or stale: %s", path)
		}
	}
	return nil
}
