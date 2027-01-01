package modeladapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

var errLargeExport = errors.New("Model exceeds the viewer limit of 1 GiB exported or 192 MiB of display data.")

// viewerElement retains only fields used for navigation. A full API export
// includes large, repeated lists of inherited members.
type viewerElement struct {
	ID        string          `json:"@id"`
	Kind      string          `json:"@type"`
	Name      string          `json:"name,omitempty"`
	Declared  string          `json:"declaredName,omitempty"`
	Short     string          `json:"declaredShortName,omitempty"`
	Qualified string          `json:"qualifiedName,omitempty"`
	Position  string          `json:"sysx:positionalName,omitempty"`
	Text      string          `json:"sysx:sourceText,omitempty"`
	Owner     json.RawMessage `json:"owner,omitempty"`
	Type      json.RawMessage `json:"type,omitempty"`
	Client    json.RawMessage `json:"client,omitempty"`
	Supplier  json.RawMessage `json:"supplier,omitempty"`
	Subject   json.RawMessage `json:"subject,omitempty"`
	Refs      json.RawMessage `json:"references,omitempty"`
	Source    json.RawMessage `json:"source,omitempty"`
	Target    json.RawMessage `json:"target,omitempty"`
	Verified  json.RawMessage `json:"verifiedRequirement,omitempty"`
	Negated   bool            `json:"isNegated,omitempty"`
	IsEnd     bool            `json:"isEnd,omitempty"`
}

func (a Adapter) ViewSources(ctx context.Context, files []bc.SourceFile) ([]json.RawMessage, error) {
	if len(files) == 0 {
		return nil, errors.New("select at least one SysML file")
	}
	tool, err := a.pinnedSysML()
	if err != nil {
		return nil, errors.New("OpenSysML 0.13.0 is unavailable. Check the installed tool and worker settings.")
	}
	rows, err := viewExport(ctx, tool, files)
	if err != nil {
		if errors.Is(err, errLargeExport) {
			return nil, errLargeExport
		}
		var diagnostic modelLoadError
		if errors.As(err, &diagnostic) {
			return nil, errors.New(diagnostic.message)
		}
		return nil, errors.New("OpenSysML could not resolve this selection. Include every imported package and check the source syntax.")
	}
	return rows, nil
}

func viewExport(ctx context.Context, tool string, files []bc.SourceFile) ([]json.RawMessage, error) {
	if windowsWorker {
		var err error
		files, err = viewerCopies(files)
		if err != nil {
			return nil, err
		}
	}
	return readDraftExport(ctx, "", tool, nil, files, readViewerElements)
}

// OpenSysML resolves packages by declaration. Short names keep the Windows
// command line small without changing the caller's paths or draft receipts.
func viewerCopies(input []bc.SourceFile) ([]bc.SourceFile, error) {
	files := slices.Clone(input)
	slices.SortFunc(files, func(a, b bc.SourceFile) int { return strings.Compare(a.Path, b.Path) })
	seen := make(map[string]bool, len(files))
	for i, f := range files {
		path, err := cleanModelPath(f.Path)
		key := strings.ToLower(path)
		if err != nil || !filepath.IsLocal(path) || filepath.ToSlash(path) != f.Path || seen[key] {
			return nil, errIncompleteDraft
		}
		seen[key] = true
		files[i].Path = fmt.Sprintf("%06d.sysml", i)
	}
	return files, nil
}

func readViewerElements(path string) ([]json.RawMessage, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > 1<<30 {
		return nil, errLargeExport
	}
	decoder := json.NewDecoder(f)
	if token, err := decoder.Token(); err != nil || token != json.Delim('[') {
		return nil, errors.New("invalid model export")
	}
	budget := 192 << 20
	var rows []json.RawMessage
	for decoder.More() {
		var row viewerElement
		if err := decoder.Decode(&row); err != nil {
			return nil, err
		}
		if row.ID == "" || row.Kind == "" {
			return nil, errors.New("missing model identity")
		}
		data, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		budget -= len(data) + 1
		if budget < 0 {
			return nil, errLargeExport
		}
		rows = append(rows, data)
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if len(rows) == 0 || decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("incomplete model export")
	}
	return rows, nil
}
