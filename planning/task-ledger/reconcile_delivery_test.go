package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDraftBindsGitComparison(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) []byte { return runFixtureGit(t, dir, args...) }
	git("init", "-q")
	git("commit", "--allow-empty", "-qm", "initial")
	base := string(git("rev-parse", "HEAD")[:40])
	requireSubtaskSuccess(t, os.WriteFile(filepath.Join(dir, "file"), []byte("change"), 0600))
	git("add", "file")
	git("commit", "-qm", "change")
	head := string(git("rev-parse", "HEAD")[:40])
	r := request{stage: "draft", head: head, base: base}
	var proof proofHeader
	proof.Source.Tree = fingerprint(git("ls-tree", "-rz", "--full-tree", head))
	proof.Draft.Paths = []string{"file"}
	proof.Draft.Diff.SHA256 = fingerprint(git("diff", "--no-ext-diff", "--binary", "--no-renames", base, head, "--"))
	requireSubtaskSuccess(t, checkRevisionPair(dir, r, proof))
	proof.Draft.Paths = []string{"foreign"}
	if checkRevisionPair(dir, r, proof) == nil {
		t.Fatal("foreign diff accepted")
	}
}

func runFixtureGit(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.org", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.org")
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err, string(data))
	}
	return data
}
