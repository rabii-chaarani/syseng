package verification_test

import (
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestArtifactWriteControls(t *testing.T) {
	for _, root := range []string{"model", "repository"} {
		for _, op := range []string{"create", "modify", "move", "delete"} {
			t.Run(root+"/"+op, func(t *testing.T) {
				dir := t.TempDir()
				file := filepath.Join(dir, "entry")
				other := filepath.Join(dir, "temp")
				write := func(name, data string) {
					t.Helper()
					if err := os.WriteFile(name, []byte(data), 0600); err != nil {
						t.Fatal(err)
					}
				}
				must := func(err error) {
					t.Helper()
					if err != nil {
						t.Fatal(err)
					}
				}
				write(file, "original")
				events := watchSetupTree(t, dir)
				var want uint32
				switch op {
				case "create":
					write(other, "new")
					must(os.Remove(other))
					want = syscall.IN_CREATE
				case "modify":
					write(file, "changed")
					write(file, "original")
					want = syscall.IN_MODIFY
				case "move":
					must(os.Rename(file, other))
					must(os.Rename(other, file))
					want = syscall.IN_MOVED_FROM | syscall.IN_MOVED_TO
				case "delete":
					must(os.Remove(file))
					write(file, "original")
					want = syscall.IN_DELETE
				}
				data, err := os.ReadFile(file)
				must(err)
				if string(data) != "original" || events()&want != want {
					t.Fatal("missed restored mutation", op)
				}
			})
		}
	}
}

// Watch every existing directory. A newly created directory is itself a
// violation. Missing capture (including watch loss or overflow) fails the test.
func watchSetupTree(t *testing.T, root string) func() uint32 {
	t.Helper()
	fd, err := syscall.InotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := syscall.Close(fd); err != nil {
			t.Error(err)
		}
	})
	const mask = syscall.IN_CREATE | syscall.IN_MODIFY | syscall.IN_ATTRIB | syscall.IN_DELETE | syscall.IN_MOVED_FROM | syscall.IN_MOVED_TO | syscall.IN_CLOSE_WRITE | syscall.IN_DELETE_SELF | syscall.IN_MOVE_SELF
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			_, err = syscall.InotifyAddWatch(fd, path, mask)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return func() uint32 {
		var seen uint32
		var buf [65536]byte
		for {
			n, err := syscall.Read(fd, buf[:])
			if err == syscall.EAGAIN {
				return seen
			}
			if err == syscall.EINTR {
				continue
			}
			if err != nil || n <= 0 {
				t.Fatal("incomplete watch", err)
			}
			for data := buf[:n]; len(data) > 0; {
				if len(data) < syscall.SizeofInotifyEvent {
					t.Fatal("truncated event")
				}
				flags := binary.NativeEndian.Uint32(data[4:])
				size := syscall.SizeofInotifyEvent + int(binary.NativeEndian.Uint32(data[12:]))
				if flags&(syscall.IN_IGNORED|syscall.IN_Q_OVERFLOW|syscall.IN_UNMOUNT) != 0 || size > len(data) {
					t.Fatal("lost observation", flags)
				}
				seen |= flags
				data = data[size:]
			}
		}
	}
}
