package modeladapter

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Use a single immutable read of the selected snapshot for both exports.
func (a Adapter) draftSnapshots(ctx context.Context, call bc.ModelEvidenceCall, needBefore bool) ([]DraftElement, []DraftElement, error) {
	root, err := a.snapshotRoot()
	if err != nil {
		return nil, nil, err
	}
	entry, err := canonicalModelEntry(root, call.ModelEntry)
	if err != nil {
		return nil, nil, err
	}
	sources, err := modelSources(root, entry)
	if err != nil {
		return nil, nil, err
	}
	base := map[string]string{}
	for _, path := range sources {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil, nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		base[rel] = string(data)
	}
	parent, err := tempParentOutsideSnapshot(root)
	if err != nil {
		return nil, nil, err
	}
	tool, err := a.pinnedSysML()
	if err != nil {
		return nil, nil, err
	}
	var prior []bc.SourceFile
	if call.DraftPredecessor != nil {
		prior = call.DraftPredecessor.Overlay
	}
	var before []DraftElement
	if needBefore {
		before, err = draftExport(ctx, parent, tool, base, prior)
		if err != nil {
			return nil, nil, err
		}
	}
	after, err := draftExport(ctx, parent, tool, base, call.Draft)
	return before, after, err
}

func draftExport(ctx context.Context, parent, tool string, base map[string]string, overlay []bc.SourceFile) ([]DraftElement, error) {
	return readDraftExport(ctx, parent, tool, base, overlay, draftElements)
}

func readDraftExport[T any](ctx context.Context, parent, tool string, base map[string]string, overlay []bc.SourceFile, read func(string) ([]T, error)) (result []T, err error) {
	root, err := os.MkdirTemp(parent, "syseng-inspect-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(root)) }()
	files := map[string]string{}
	for _, file := range overlay {
		rel, err := cleanModelPath(file.Path)
		if _, exists := files[rel]; err != nil || filepath.ToSlash(rel) != file.Path || exists {
			return nil, errIncompleteDraft
		}
		files[rel] = file.Contents
	}
	for rel, text := range base {
		if _, replaced := files[rel]; !replaced {
			files[rel] = text
		}
	}
	var paths []string
	for rel, text := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		if err := createStagedFile(path, []byte(text), 0400); err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	slices.Sort(paths)
	if windowsWorker {
		// Only the selected files exist here. One directory argument avoids
		// the Windows command-line limit for large multi-package models.
		paths = []string{root}
	}
	if err := validateModelAPI(ctx, root, tool, paths); err != nil {
		return nil, err
	}
	scratch, err := os.MkdirTemp(parent, "syseng-inspect-output-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(scratch)) }()
	output := filepath.Join(scratch, "export.json")
	if err := convertModelAPI(ctx, root, tool, paths, output, filepath.Join(scratch, "library.json")); err != nil {
		return nil, err
	}
	return read(output)
}

// Compare full resolved records, retaining relationships and values beyond
// the narrower projection used for model browsing. Ignore source positioning.
func draftElements(path string) ([]DraftElement, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var records []map[string]json.RawMessage
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	var elements []DraftElement
	for _, record := range records {
		var element DraftElement
		if json.Unmarshal(record["@id"], &element.ID) != nil || json.Unmarshal(record["@type"], &element.Kind) != nil || element.ID == "" || element.Kind == "" {
			return nil, errIncompleteDraft
		}
		if q, ok := record["qualifiedName"]; ok && json.Unmarshal(q, &element.QualifiedName) != nil {
			return nil, errIncompleteDraft
		}
		element.span = declarationLocation(record)
		for key := range record {
			if strings.HasPrefix(key, "sysx:source") {
				delete(record, key)
			}
		}
		value, err := json.Marshal(record)
		if err != nil {
			return nil, err
		}
		element.Fingerprint = fmt.Sprintf("%x", sha256.Sum256(value))
		elements = append(elements, element)
	}
	return elements, nil
}
