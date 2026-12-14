package modeladapter

import (
	"errors"
	"fmt"
	"path/filepath"
)

func (p *sourceGenerationProjector) recordInventory(sources []string) error {
	for _, source := range sources {
		relative, err := filepath.Rel(p.root, source)
		if err != nil {
			return fmt.Errorf("identify selected model source: %w", err)
		}
		if !filepath.IsLocal(relative) {
			return errors.New("selected model source is outside the configured snapshot")
		}
		p.inventory[filepath.Clean(source)] = filepath.ToSlash(relative)
	}
	if len(p.inventory) == 0 {
		return errors.New("selected model source inventory is empty")
	}
	if len(sources) == 1 {
		p.onlySource = p.inventory[filepath.Clean(sources[0])]
	}
	return nil
}

func (p *sourceGenerationProjector) sourceDocumentPath(document string) (string, error) {
	path := filepath.FromSlash(document)
	if !filepath.IsAbs(path) {
		path = filepath.Join(p.root, path)
	}
	relative, exists := p.inventory[filepath.Clean(path)]
	if !exists {
		return "", errors.New("OpenSysML source document is outside the selected input inventory")
	}
	return relative, nil
}
