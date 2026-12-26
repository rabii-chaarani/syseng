package repositoryAdapter_test

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

func TestExaminationIndexUsesOnlyExactCommittedLines(t *testing.T) {
	root := newImmutableGitRepo(t, "exam").workTree
	contents := []byte("fn open_file() { read_file(); }\n")
	writeImmutableGitFile(t, root, "src/cli/file.rs", contents)
	writeImmutableGitFile(t, root, "src/tests/file.rs", []byte("fn sample() {}\n"))
	gitAt(t, pinnedGitExecutable, root, "add", "--all")
	gitAt(t, pinnedGitExecutable, root, "commit", "-qm", "selected")
	commit := gitText(t, pinnedGitExecutable, root, "rev-parse", "HEAD")
	reader, err := repo.NewImmutableGitReader(pinnedGitExecutable, []repo.GitSnapshotRegistration{{ProjectID: "project", SelectionKey: commit, CommitID: commit, GitDir: filepath.Join(root, ".git")}})
	if err != nil {
		t.Fatal(err)
	}
	writeImmutableGitFile(t, root, "src/cli/file.rs", []byte("fn changed() {}"))
	scope := bc.EvidenceScope{ProjectId: "project", SnapshotId: commit}
	index := repo.ExaminationIndex{Standalone: true, Scope: scope, Directory: "src", Entry: "model/SubmittedDraft.sysml", Generation: "verified-index", Files: []repo.ExaminationFile{
		{Path: "src/cli/file.rs", SHA256: fmt.Sprintf("%x", sha256.Sum256(contents)), Sites: []repo.GraphSite{{Kind: "function", Name: "open_file", Line: 1}, {Kind: "call", Name: "read_file", Line: 1}}},
		{Path: "src/tests/file.rs", SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("fn sample() {}\n"))), Sites: []repo.GraphSite{{Kind: "function", Name: "sample", Line: 1}}}}}
	if err := index.Verify(t.Context(), reader); err != nil {
		t.Fatal(err)
	}
	call := bc.RepositoryEvidenceCall{Scope: scope, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "q"}, Selection: []string{"src/cli"}, UseCaseId: "UC14"}
	observe := index.Observer(reader)
	got, err := observe(t.Context(), call)
	if err != nil || got.Examination == nil || len(got.Examination.CitedEvidence) != 2 || len(got.Examination.Gaps) == 0 {
		t.Fatalf("wrong scope: %+v %v", got, err)
	}
	for _, selection := range []string{"src/../src", "src/tests/..", "src/cli-not-a-prefix", "other"} {
		call.Selection[0] = selection
		got, err = observe(t.Context(), call)
		if err != nil || got.Examination != nil || len(got.Gaps) == 0 {
			t.Fatal("unsafe scope admitted", selection)
		}
	}
	f := &index.Files[0]
	f.Sites[0].Name = "changed"
	if index.Verify(t.Context(), reader) == nil {
		t.Fatal("invented source claim")
	}
	f.Sites[0].Name = "open_file"
	f.SHA256 = "wrong"
	if index.Verify(t.Context(), reader) == nil {
		t.Fatal("changed digest")
	}
}
