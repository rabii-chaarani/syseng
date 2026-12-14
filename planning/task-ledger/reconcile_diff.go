package main

import (
	"fmt"
	"slices"
	"strings"
)

func checkGitDiff(git func(...string) ([]byte, error), r request, proof proofHeader) error {
	paths, err := git("diff", "--no-renames", "--name-only", "-z", r.base, r.head, "--")
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(paths), "\x00"), "\x00")
	slices.Sort(expected)
	slices.Sort(proof.Draft.Paths)
	if !slices.Equal(expected, proof.Draft.Paths) {
		return fmt.Errorf("draft paths differ from the Git comparison")
	}
	diff, err := git("diff", "--no-ext-diff", "--binary", "--no-renames", r.base, r.head, "--")
	if err != nil || fingerprint(diff) != proof.Draft.Diff.SHA256 {
		return fmt.Errorf("draft diff does not match candidate")
	}
	return nil
}
