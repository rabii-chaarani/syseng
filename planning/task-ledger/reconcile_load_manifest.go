package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func (s *snapshot) loadManifest() error {
	for _, name := range []string{"go.mod", "go.sum", ".opensysml-go.json"} {
		data, err := os.ReadFile(filepath.Join(s.Root, name))
		if err != nil {
			return err
		}
		s.Files[name] = fingerprint(data)
		if name == ".opensysml-go.json" {
			s.Manifest = data
			var m struct{ Model string }
			if err = json.Unmarshal(data, &m); err != nil {
				return err
			}
			s.ManifestModel = m.Model
		}
	}
	return nil
}
