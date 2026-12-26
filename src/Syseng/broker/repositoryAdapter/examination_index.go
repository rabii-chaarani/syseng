package repositoryAdapter

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// ExaminationIndex is an offline codebaseGraph projection enrolled for a single
// immutable revision. It contains locations, not free-form claims from a caller.
type ExaminationIndex struct {
	Standalone                   bool
	Scope                        bc.EvidenceScope
	Entry, Directory, Generation string
	Files                        []ExaminationFile
}

type ExaminationFile struct {
	Path, SHA256 string
	Sites        []GraphSite
}

type GraphSite struct {
	Kind, Name string
	Line       int
}

var errExaminationIndex = errors.New("unverified repository examination index")
var siteName = regexp.MustCompile("^[A-Za-z_][A-Za-z_0-9]*$")

func (i ExaminationIndex) Verify(ctx context.Context, r *ImmutableGitReader) error {
	if _, err := validateGitRelativePath(i.Directory); err != nil || i.Generation == "" || len(i.Files) == 0 {
		return errExaminationIndex
	}
	if i.Standalone {
		if i.Entry != "model/SubmittedDraft.sysml" || !r.withoutModel(ctx, i.Scope) {
			return errExaminationIndex
		}
	} else if _, err := r.ReadFile(ctx, i.Scope, i.Entry); err != nil {
		return errExaminationIndex
	}
	refs, err := i.citations(ctx, r, i.Directory)
	if err != nil || len(refs) == 0 {
		return errExaminationIndex
	}
	return nil
}

func (i ExaminationIndex) citations(ctx context.Context, r *ImmutableGitReader, dir string) ([]string, error) {
	if dir != i.Directory && !strings.HasPrefix(dir, i.Directory+"/") {
		return nil, errExaminationIndex
	}
	if _, err := validateGitRelativePath(dir); err != nil {
		return nil, errExaminationIndex
	}
	blobs, err := r.examinationBlobs(ctx, i.Scope, dir, i.Files)
	if err != nil {
		return nil, err
	}
	var refs []string
	seen := map[string]bool{}
	for _, f := range i.Files {
		if !strings.HasPrefix(f.Path, i.Directory+"/") || seen[f.Path] || path.Clean(f.Path) != f.Path {
			return nil, errExaminationIndex
		}
		seen[f.Path] = true
		if !strings.HasPrefix(f.Path, dir+"/") {
			continue
		}
		data, ok := blobs[f.Path]
		if !ok || fmt.Sprintf("%x", sha256.Sum256(data)) != f.SHA256 {
			return nil, errExaminationIndex
		}
		lines := strings.Split(string(data), "\n")
		for _, s := range f.Sites {
			if !s.matches(lines) {
				return nil, errExaminationIndex
			}
			refs = append(refs, fmt.Sprintf("%s:%s:%d %s %s", i.Scope.SnapshotId, f.Path, s.Line, s.Kind, s.Name))
		}
	}
	slices.Sort(refs)
	return slices.Compact(refs), ctx.Err()
}

func (s GraphSite) matches(lines []string) bool {
	if s.Line < 1 || s.Line > len(lines) || !siteName.MatchString(s.Name) {
		return false
	}
	if s.Kind != "function" && s.Kind != "method" && s.Kind != "call" {
		return false
	}
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(s.Name) + `\b`).MatchString(lines[s.Line-1])
}

func (i ExaminationIndex) Observer(r *ImmutableGitReader) func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
	return func(ctx context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
		out := bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new(i.Generation)}
		if c.UseCaseId != "UC14" || c.Scope != i.Scope || c.Exchange == nil || i.Generation == "" {
			return out, errExaminationIndex
		}
		if len(c.Selection) != 1 {
			out.Gaps = []string{"Select an indexed repository directory under " + i.Directory}
			return out, nil
		}
		dir := c.Selection[0]
		refs, err := i.citations(ctx, r, dir)
		if err != nil || len(refs) == 0 {
			out.Gaps = []string{"No verified evidence for that directory. Select a directory under " + i.Directory + " or refresh the registered index."}
			return out, nil
		}
		out.Examination = &bc.Examination{SnapshotId: c.Scope.SnapshotId, Scope: dir, Accessible: true, ClearScope: true, CitedEvidence: refs,
			Gaps: []string{"Static observations only. Runtime behavior and test results are unverified.", "The index includes selected declarations and call sites. Other constructs and files outside the registered scope are unassessed."}}
		return out, nil
	}
}

// A missing or unreadable model entry never selects standalone validation.
func (r *ImmutableGitReader) withoutModel(ctx context.Context, scope bc.EvidenceScope) bool {
	snapshot, ok := r.scopes[scope]
	if !ok {
		return false
	}
	raw, err := r.gitOutput(ctx, snapshot, "ls-tree", "-rz", snapshot.commitID)
	if err != nil || len(raw) == 0 {
		return false
	}
	for _, line := range strings.Split(string(raw), "\x00") {
		if strings.HasPrefix(line, "160000 ") || strings.HasSuffix(strings.ToLower(line), ".sysml") {
			return false
		}
	}
	return true
}
