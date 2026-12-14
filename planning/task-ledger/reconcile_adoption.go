package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// Later approved snapshots enter through the protected integration branches.
// The global ledger pins stay immutable for lookup of historical receipts.
func integratedSnapshot(s snapshot) error {
	head, err := exec.Command("git", "-C", s.Root, "rev-parse", "--verify", "HEAD").Output()
	if err != nil {
		return fmt.Errorf("unverifiable model checkout: %w", err)
	}
	commit := strings.TrimSpace(string(head))
	if !approvedBase(s.Root, commit) {
		return fmt.Errorf("model advancement needs the fetched dev or main tip")
	}
	if err = verifyCommitModel(s.Root, commit, s.Model); err != nil {
		return err
	}
	manifest, err := exec.Command("git", "-C", s.Root, "show", commit+":.opensysml-go.json").Output()
	if err != nil || fingerprint(manifest) != s.Files[".opensysml-go.json"] {
		return fmt.Errorf("manifest differs from approved checkout")
	}
	return verifyGeneratedMembers(s)
}

func approvedBase(root, commit string) bool {
	for _, name := range []string{"refs/remotes/origin/dev", "refs/remotes/origin/main"} {
		ref, err := exec.Command("git", "-C", root, "rev-parse", "--verify", name).Output()
		if err == nil && strings.TrimSpace(string(ref)) == commit {
			return true
		}
	}
	return false
}
