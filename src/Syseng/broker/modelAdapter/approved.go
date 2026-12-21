package modeladapter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

var errApprovedSource = errors.New("unverified or conflicting earlier draft source")

// WithApprovedSources constructs the project view for one protected design
// operation. Records supplies the current approved source closure. The owner
// must keep the view alive until both inspection and validation have stopped.
func (a Adapter) WithApprovedSources(ctx context.Context, sources []bc.UC01WorkingDraftSource) (Adapter, func(), error) {
	if err := ctx.Err(); err != nil {
		return Adapter{}, nil, err
	}
	if len(sources) == 0 {
		return a, func() {}, nil
	}
	root, err := a.snapshotRoot()
	if err != nil {
		return Adapter{}, nil, err
	}
	base := sources[0].Base
	entry, err := canonicalModelEntry(root, base.ModelEntry)
	if err != nil || filepath.ToSlash(entry) != base.ModelEntry || base.Scope != a.Scope || !draftLabels([]string{a.Scope.ProjectId, a.Scope.SnapshotId}) {
		return Adapter{}, nil, errApprovedSource
	}
	overlay, err := approvedOverlay(sources)
	if err != nil {
		return Adapter{}, nil, err
	}
	parent, err := tempParentOutsideSnapshot(root)
	if err != nil {
		return Adapter{}, nil, err
	}
	workspace, err := os.MkdirTemp(parent, "syseng-approved-")
	if err != nil {
		return Adapter{}, nil, err
	}
	if err := stageApproved(ctx, root, entry, workspace, overlay); err != nil {
		return Adapter{}, nil, errors.Join(err, os.RemoveAll(workspace))
	}
	a.SnapshotRoot = workspace
	a.scenarios = nil
	return a, sync.OnceFunc(func() { _ = os.RemoveAll(workspace) }), nil
}

func approvedOverlay(sources []bc.UC01WorkingDraftSource) (map[string]string, error) {
	files := map[string]string{}
	stages := map[string]bc.UC01WorkingDraftSource{}
	keys := map[string]bool{}
	base := sources[0].Base
	dir := filepath.Dir(filepath.FromSlash(base.ModelEntry))
	for _, source := range sources {
		r := source.Revision
		if _, seen := stages[r.StageName]; seen || keys[r.RevisionKey] || source.Base != base || !draftLabels([]string{r.StageName, r.RevisionKey}) || len(source.Overlay) == 0 || draftFingerprint(modelvalue.List[bc.SourceFile](source.Overlay)) != r.Fingerprint {
			return nil, errApprovedSource
		}
		stages[r.StageName] = source
		keys[r.RevisionKey] = true
		for _, file := range source.Overlay {
			path, err := cleanModelPath(file.Path)
			if _, exists := files[path]; err != nil || exists || file.Path != filepath.ToSlash(path) || !strings.HasPrefix(path, dir+string(filepath.Separator)) || !utf8.ValidString(file.Contents) {
				return nil, errApprovedSource
			}
			files[path] = file.Contents
		}
	}
	if !approvedClosure(stages) {
		return nil, errApprovedSource
	}
	return files, nil
}

func approvedClosure(stages map[string]bc.UC01WorkingDraftSource) bool {
	verified := map[string]bool{}
	var visit func(string) bool
	visit = func(stage string) bool {
		if complete, seen := verified[stage]; seen {
			return complete
		}
		verified[stage] = false
		inputs := map[string]bool{}
		for _, input := range stages[stage].ObservedInputs {
			prior, ok := stages[input.StageName]
			if !ok || prior.Revision != input || inputs[input.StageName] || !visit(input.StageName) {
				return false
			}
			inputs[input.StageName] = true
		}
		verified[stage] = true
		return true
	}
	for stage := range stages {
		if !visit(stage) {
			return false
		}
	}
	return true
}
