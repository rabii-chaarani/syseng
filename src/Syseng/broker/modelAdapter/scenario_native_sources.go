package modeladapter

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) openNativeScenarioModel(ctx context.Context, root string, paths []string) (*scenarioAPIModel, error) {
	selected, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer selected.Close()

	parent, err := tempParentOutsideSnapshot(root)
	if err != nil {
		return nil, err
	}
	scratch, err := os.MkdirTemp(parent, "syseng-scenario-sources-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(scratch)

	sort.Slice(paths, func(i, j int) bool { return filepath.ToSlash(paths[i]) < filepath.ToSlash(paths[j]) })
	sources := make([]contracts.SourceFile, 0, len(paths))
	snapshotPaths := make([]string, 0, len(paths))
	for _, path := range paths {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return nil, err
		}
		data, err := selected.ReadFile(relative)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(data) {
			return nil, fmt.Errorf("selected scenario source is not UTF-8: %s", relative)
		}
		local := filepath.Join(scratch, relative)
		if err := os.MkdirAll(filepath.Dir(local), 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(local, data, 0o600); err != nil {
			return nil, err
		}
		sources = append(sources, contracts.SourceFile{Path: filepath.ToSlash(relative), Contents: string(data)})
		snapshotPaths = append(snapshotPaths, local)
	}
	encoded, err := json.Marshal(sources)
	if err != nil {
		return nil, err
	}
	export, err := a.openModelAPIWithSources(ctx, scratch, snapshotPaths)
	if err != nil {
		return nil, err
	}
	model, err := newScenarioAPIModel(export)
	if err != nil {
		return nil, err
	}
	model.sourceJSON = encoded
	return model, nil
}
