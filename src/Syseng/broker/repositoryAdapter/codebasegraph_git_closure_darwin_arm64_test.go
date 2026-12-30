//go:build syseng_codebasegraph && darwin && arm64 && cgo

package repositoryAdapter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCodebaseGraphGitClosureChecksEveryEntry(t *testing.T) {
	uid, gid := uint32(os.Geteuid()), uint32(os.Getegid())

	t.Run("sealed objects packs and refs are accepted", func(t *testing.T) {
		root, _ := newCodebaseGraphClosureFixture(t)
		if err := validateCodebaseGraphGitClosure(root, uid, gid); err != nil {
			t.Fatalf("validate sealed Git closure: %v", err)
		}
	})
	t.Run("wrong owner is refused", func(t *testing.T) {
		root, _ := newCodebaseGraphClosureFixture(t)
		if err := validateCodebaseGraphGitClosure(root, uid+1, gid); err == nil {
			t.Fatal("Git closure with the wrong role owner was accepted")
		}
	})
	t.Run("group writable file is refused", func(t *testing.T) {
		root, pack := newCodebaseGraphClosureFixture(t)
		if err := os.Chmod(pack, 0o660); err != nil {
			t.Fatal(err)
		}
		if err := validateCodebaseGraphGitClosure(root, uid, gid); err == nil {
			t.Fatal("group-writable Git object was accepted")
		}
	})
	t.Run("hard linked file is refused", func(t *testing.T) {
		root, pack := newCodebaseGraphClosureFixture(t)
		if err := makeCodebaseGraphClosureWritable(root); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(pack, filepath.Join(root, "refs", "heads", "linked-object")); err != nil {
			t.Fatal(err)
		}
		sealCodebaseGraphClosure(t, root)
		if err := validateCodebaseGraphGitClosure(root, uid, gid); err == nil {
			t.Fatal("hard-linked Git object was accepted")
		}
	})
	t.Run("symlink is refused", func(t *testing.T) {
		root, _ := newCodebaseGraphClosureFixture(t)
		if err := makeCodebaseGraphClosureWritable(root); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("/outside/git-object", filepath.Join(root, "objects", "pack", "outside")); err != nil {
			t.Fatal(err)
		}
		sealCodebaseGraphClosure(t, root)
		if err := validateCodebaseGraphGitClosure(root, uid, gid); err == nil {
			t.Fatal("linked Git object was accepted")
		}
	})
}

func newCodebaseGraphClosureFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	t.Cleanup(func() {
		_ = makeCodebaseGraphClosureWritable(root)
	})
	for _, dir := range []string{
		filepath.Join(root, "objects", "pack"),
		filepath.Join(root, "refs", "heads"),
	} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	pack := filepath.Join(root, "objects", "pack", "pack-test.pack")
	for path, contents := range map[string]string{
		filepath.Join(root, "HEAD"):   "ref: refs/heads/main\n",
		filepath.Join(root, "config"): "[core]\n\tbare = true\n",
		pack:                          "pack data\n",
		filepath.Join(root, "objects", "pack", "pack-test.idx"): "pack index\n",
		filepath.Join(root, "refs", "heads", "main"):            "0123456789012345678901234567890123456789\n",
	} {
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := sealCodebaseGraphClosureOwnership(t, root, uint32(os.Geteuid()), uint32(os.Getegid())); err != nil {
		t.Fatal(err)
	}
	return root, pack
}

func sealCodebaseGraphClosureOwnership(t *testing.T, root string, uid, gid uint32) error {
	t.Helper()
	var paths []string
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink == 0 {
			if err := os.Chown(path, int(uid), int(gid)); err != nil {
				return err
			}
		}
		paths = append(paths, path)
		return nil
	}); err != nil {
		return err
	}
	for index := len(paths) - 1; index >= 0; index-- {
		info, err := os.Lstat(paths[index])
		if err != nil {
			return err
		}
		if info.IsDir() {
			if err := os.Chmod(paths[index], 0o550); err != nil {
				return err
			}
		} else if info.Mode().IsRegular() {
			if err := os.Chmod(paths[index], 0o440); err != nil {
				return err
			}
		}
	}
	return nil
}

func makeCodebaseGraphClosureWritable(root string) error {
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.Chmod(path, 0o700)
		}
		return nil
	})
}

func sealCodebaseGraphClosure(t *testing.T, root string) {
	t.Helper()
	if err := sealCodebaseGraphClosureOwnership(t, root, uint32(os.Geteuid()), uint32(os.Getegid())); err != nil {
		t.Fatal(err)
	}
}
