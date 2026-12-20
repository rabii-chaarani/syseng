//go:build darwin && arm64

package repositoryAdapter_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func observeModuleProjectWrites(t *testing.T, root string) func() {
	t.Helper()
	queue, err := syscall.Kqueue()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Close(queue) })

	watched := map[uint64]string{}
	err = filepath.WalkDir(root, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return nil
		}
		fd, err := syscall.Open(name, syscall.O_RDONLY|syscall.O_NOFOLLOW, 0)
		if err != nil {
			return err
		}
		t.Cleanup(func() { _ = syscall.Close(fd) })
		var event syscall.Kevent_t
		syscall.SetKevent(&event, fd, syscall.EVFILT_VNODE, syscall.EV_ADD|syscall.EV_CLEAR)
		// The content watch leaves access-time metadata to the filesystem.
		event.Fflags = syscall.NOTE_WRITE | syscall.NOTE_DELETE | syscall.NOTE_RENAME | syscall.NOTE_LINK | syscall.NOTE_EXTEND
		watched[event.Ident] = name
		_, err = syscall.Kevent(queue, []syscall.Kevent_t{event}, nil, nil)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	readEvents := func() []syscall.Kevent_t {
		events := make([]syscall.Kevent_t, len(watched))
		count, err := syscall.Kevent(queue, nil, events, &syscall.Timespec{})
		if err != nil {
			t.Fatal(err)
		}
		return events[:count]
	}

	canary := filepath.Join(root, "transient-write-calibration")
	if err := os.WriteFile(canary, []byte("probe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(canary); err != nil {
		t.Fatal(err)
	}
	if len(readEvents()) == 0 {
		t.Fatal("project watcher missed a transient creation and deletion")
	}
	return func() {
		t.Helper()
		for _, event := range readEvents() {
			t.Errorf("module observation changed project path %s: event flags %#x", watched[event.Ident], event.Fflags)
		}
	}
}
