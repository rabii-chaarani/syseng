package main

import (
	"fmt"
	"os/exec"
)

func verifyTaskSource(s snapshot, proof proofHeader) error {
	// A local uncommitted snapshot has a content identity. A Git receipt can
	// instead name an immutable commit from any linked checkout.
	if proof.Source.Revision == hashValue(s.Files) && proof.Source.Tree == proof.Source.Revision {
		if proof.Model.SHA256 != s.Model {
			return fmt.Errorf("local receipt needs the exact approved checkout model")
		}
		return nil
	}
	tree, err := exec.Command("git", "-C", s.Root, "ls-tree", "-rz", "--full-tree", proof.Source.Revision).Output()
	if err != nil || fingerprint(tree) != proof.Source.Tree {
		return fmt.Errorf("receipt does not match a current snapshot or its pinned Git tree")
	}
	return verifyCommitModel(s.Root, proof.Source.Revision, proof.Model.SHA256)
}
