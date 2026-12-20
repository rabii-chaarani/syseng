package main

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
)

type snapshot struct {
	Approved      map[string]string
	Root          string
	Model         string
	ManifestModel string
	Files         map[string]string
	Manifest      []byte `json:"-"`
}

func fingerprint(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func capture(root string) (snapshot, error) {
	if root == "" {
		return snapshot{}, fmt.Errorf("supply --root for initial audit")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return snapshot{}, err
	}
	s := snapshot{Root: root, Files: map[string]string{}}
	for _, dir := range []string{"model", "src", "tests", "planning/internal", "planning/tdd-plan", "planning/task-ledger"} {
		if err = filepath.WalkDir(filepath.Join(root, dir), s.observe); err != nil {
			return s, err
		}
	}
	if err = s.modelHash(); err != nil {
		return s, err
	}
	err = s.loadManifest()
	return s, err
}
