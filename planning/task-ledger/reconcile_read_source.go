package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func (s snapshot) readSource(path string) error {
	name, err := filepath.Rel(s.Root, path)
	if err != nil {
		return err
	}
	name = filepath.ToSlash(name)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s.Files[name] = fingerprint(data)
	return nil
}
func hashValue(x any) string {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return fingerprint(b)
}
