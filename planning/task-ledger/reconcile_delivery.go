package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"slices"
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

// Delivery covers the immutable candidate, including its model. The checked
// out working tree can belong to a completely different in-flight task.
func verifyDeliveryModel(root string, r request, proof proofHeader) error {
	if !approvedBase(root, r.base) {
		return fmt.Errorf("base must match a fetched approved branch tip")
	}
	return verifyCommitModel(root, r.head, proof.Model.SHA256)
}

func verifyCommitModel(root, rev, model string) error {
	manifest, err := exec.Command("git", "-C", root, "show", rev+":.opensysml-go.json").Output()
	if err != nil {
		return fmt.Errorf("missing candidate model manifest: %w", err)
	}
	var pin struct{ Model string }
	if err = json.Unmarshal(manifest, &pin); err != nil || pin.Model != model {
		return fmt.Errorf("candidate manifest differs from the approved model")
	}
	data, err := exec.Command("git", "-C", root, "archive", "--format=tar", rev, "model").Output()
	if err != nil {
		return err
	}
	reader := tar.NewReader(bytes.NewReader(data))
	files := map[string][32]byte{}
	for {
		h, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if !strings.HasSuffix(h.Name, ".sysml") {
			continue
		}
		if h.Typeflag != tar.TypeReg {
			return fmt.Errorf("unexpected model entry %s", h.Name)
		}
		body, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		files[h.Name] = sha256.Sum256(body)
	}
	sum := sha256.New()
	for _, path := range sortedIDs(files) {
		sum.Write([]byte(path + "\x00"))
		digest := files[path]
		sum.Write(digest[:])
	}
	if fmt.Sprintf("%x", sum.Sum(nil)) != model {
		return fmt.Errorf("candidate model files differ from approved revision")
	}
	return nil
}
