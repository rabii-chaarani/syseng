//go:build darwin && arm64

package repositoryAdapter_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func observeModuleProjectWrites(t *testing.T, root string) func() {
	t.Helper()
	var err error
	root, err = canonicalUC05Path(root)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	err = filepath.WalkDir(root, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Type().IsRegular() {
			paths = append(paths, name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	watcher := watchModuleVnodes(context.Background(), t, paths, moduleVnodeFlags)
	canary := filepath.Join(root, "transient-write-calibration")
	if err := os.WriteFile(canary, []byte("probe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(canary); err != nil {
		t.Fatal(err)
	}
	if len(watcher.events(t, 2)) == 0 {
		t.Fatal("project watcher missed a transient creation and deletion")
	}
	return func() {
		t.Helper()
		for _, event := range watcher.events(t, len(watcher.opened)) {
			t.Errorf("module observation changed project path %s: event flags %#x", watcher.opened[event.Ident], event.Fflags)
		}
	}
}

const moduleVnodeFlags = syscall.NOTE_WRITE | syscall.NOTE_DELETE | syscall.NOTE_RENAME | syscall.NOTE_LINK | syscall.NOTE_EXTEND

type moduleVnodeWatch struct {
	queue  int
	opened map[uint64]string
	fds    []int
	closed bool
}

func watchModuleVnodes(ctx context.Context, t *testing.T, paths []string, fflags uint32) *moduleVnodeWatch {
	t.Helper()
	syscall.ForkLock.Lock()
	queue, err := syscall.Kqueue()
	if err == nil {
		syscall.CloseOnExec(queue)
	}
	syscall.ForkLock.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	watcher := &moduleVnodeWatch{queue: queue, opened: map[uint64]string{}}
	t.Cleanup(watcher.close)
	for _, name := range paths {
		if err := checkUC05Context(ctx); err != nil {
			t.Fatal(err)
		}
		absolute, err := filepath.Abs(name)
		if err != nil {
			t.Fatal(err)
		}
		syscall.ForkLock.RLock()
		fd, err := syscall.Open(absolute, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if err == nil {
			syscall.CloseOnExec(fd)
		}
		syscall.ForkLock.RUnlock()
		if err != nil {
			t.Fatal(err)
		}
		watcher.fds = append(watcher.fds, fd)
		var event syscall.Kevent_t
		syscall.SetKevent(&event, fd, syscall.EVFILT_VNODE, syscall.EV_ADD|syscall.EV_CLEAR)
		event.Fflags = fflags
		watcher.opened[event.Ident] = absolute
		if _, err := syscall.Kevent(queue, []syscall.Kevent_t{event}, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	return watcher
}

func (watcher *moduleVnodeWatch) events(t *testing.T, maximum int) []syscall.Kevent_t {
	t.Helper()
	if maximum < 1 {
		maximum = 1
	}
	events := make([]syscall.Kevent_t, maximum)
	count, err := syscall.Kevent(watcher.queue, nil, events, &syscall.Timespec{})
	if err != nil {
		t.Fatal(err)
	}
	return events[:count]
}

func (watcher *moduleVnodeWatch) close() {
	if watcher.closed {
		return
	}
	watcher.closed = true
	for _, fd := range watcher.fds {
		_ = syscall.Close(fd)
	}
	_ = syscall.Close(watcher.queue)
}
