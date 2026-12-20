package modeladapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func exportModelAPI(ctx context.Context, root, sysml string, sources []string) (result modelAPIExport, err error) {
	tempParent, err := tempParentOutsideSnapshot(root)
	if err != nil {
		return modelAPIExport{}, err
	}
	tempDir, err := os.MkdirTemp(tempParent, "syseng-model-adapter-")
	if err != nil {
		return modelAPIExport{}, fmt.Errorf("create resolved-model output directory: %w", err)
	}
	defer func() {
		if cleanup := os.RemoveAll(tempDir); cleanup != nil {
			result = modelAPIExport{}
			err = errors.Join(err, workerInfrastructure(cleanup))
		}
	}()
	output := filepath.Join(tempDir, "resolved.json")
	libraryReferences := filepath.Join(tempDir, "library-references.json")
	if err := convertModelAPI(ctx, root, sysml, sources, output, libraryReferences); err != nil {
		return modelAPIExport{}, err
	}
	return readModelAPIExport(output, libraryReferences)
}

func convertModelAPI(ctx context.Context, root, sysml string, sources []string, output, libraryReferences string) error {
	args := []string{"-no-record-cache", "-convert", "api-json", "-library-references", libraryReferences, "-o", output}
	args = append(args, sources...)
	if windowsWorker {
		root = filepath.Dir(output)
	}
	_, stderr, err := run(ctx, root, sysml, args...)
	if err != nil {
		return errors.New(commandFailure("OpenSysML resolved export", stderr, err))
	}
	return nil
}

func readModelAPIExport(path, libraryPath string) (modelAPIExport, error) {
	elements, err := readAPIElements(path)
	if err != nil {
		return modelAPIExport{}, err
	}
	libraries, err := readAPIElements(libraryPath)
	if err != nil {
		return modelAPIExport{}, err
	}
	for i := range libraries {
		libraries[i].IsLibraryElement = true
	}
	return modelAPIExport{elements: elements, libraryReferences: libraries}, nil
}
