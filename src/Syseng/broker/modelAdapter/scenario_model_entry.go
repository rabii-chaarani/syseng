package modeladapter

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

func exerciseModelEntry(root, modelKey string) (string, error) {
	entry, err := canonicalModelEntry(root, modelKey)
	if err != nil {
		return "", err
	}
	if _, err := modelSourceRoot(root, entry); err != nil {
		return "", err
	}
	return filepath.ToSlash(entry), nil
}

func validateBoundModelEntry(root, entry string) error {
	if _, canonical, err := modelEntry(root, entry); err != nil {
		return err
	} else if filepath.ToSlash(canonical) != entry {
		return errors.New("scenario model entry no longer matches its canonical selection")
	}
	return nil
}

func readBoundModelEntry(root, entry string) error {
	file, err := os.Open(filepath.Join(root, filepath.FromSlash(entry)))
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(io.Discard, file)
	return err
}
