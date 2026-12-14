package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// Use commit identities, not mutable tracking names. The diff proof and listed
// paths must describe the same exact pair reviewed for draft publication.
func checkRevisionPair(root string, r request, proof proofHeader) error {
	if r.head == r.base || strings.Trim(r.base, "0123456789abcdef") != "" {
		return fmt.Errorf("require distinct hexadecimal delivery commits")
	}
	git := func(args ...string) ([]byte, error) {
		return exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	}
	if _, err := git("merge-base", "--is-ancestor", r.base, r.head); err != nil {
		return fmt.Errorf("head does not contain the approved base")
	}
	tree, err := git("ls-tree", "-rz", "--full-tree", r.head)
	if err != nil || fingerprint(tree) != proof.Source.Tree {
		return fmt.Errorf("receipt does not identify the Git tree at %s", r.head)
	}
	if r.stage != "draft" {
		return nil
	}
	return checkGitDiff(git, r, proof)
}
