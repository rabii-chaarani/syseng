//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"bytes"
	"crypto/rand"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"path/filepath"
)

// A completed rename is never rolled back. A sync error afterwards needs
// independent readback, not another signing or publication attempt.
func publishN1File(path string, data []byte, mode uint32, live func() bool) error {
	if live == nil {
		return errInstallation
	}
	fd, err := unix.Open(filepath.Dir(path), unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	tmp := ".pending-" + rand.Text()
	out, err := unix.Openat(fd, tmp, unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(out), tmp)
	defer f.Close()
	defer unix.Unlinkat(fd, tmp, 0)
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = unix.Fchmod(out, mode); err != nil {
		return err
	}
	if _, err = unix.FcntlInt(f.Fd(), unix.F_FULLFSYNC, 0); err != nil {
		return err
	}
	if !live() {
		return errInstallation
	}
	if err = unix.RenameatxNp(fd, tmp, fd, filepath.Base(path), unix.RENAME_EXCL); err != nil {
		return err
	}
	if err = unix.Fsync(fd); err != nil {
		return err
	}
	_, err = unix.FcntlInt(f.Fd(), unix.F_FULLFSYNC, 0)
	return err
}

func readN1File(path string, uid, gid int, mode uint16) ([]byte, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode != unix.S_IFREG|mode || st.Nlink != 1 ||
		int(st.Uid) != uid || int(st.Gid) != gid || !noManagedACL(path) {
		return nil, errInstallation
	}
	// The exact pinned full-model inventory is the largest file in this format.
	const inventoryBytes = 587197
	if st.Size <= 0 || st.Size > inventoryBytes {
		return nil, errInstallation
	}
	b, err := io.ReadAll(io.LimitReader(f, st.Size+1))
	if err != nil || int64(len(b)) != st.Size {
		return nil, errInstallation
	}
	var after unix.Stat_t
	if unix.Lstat(path, &after) != nil || st.Ino != after.Ino || st.Dev != after.Dev || st.Ctim != after.Ctim {
		return nil, errInstallation
	}
	return b, nil
}

func (fs n1AuthorityFiles) readPublic(name string) ([]byte, error) {
	return readN1File(filepath.Join(fs.authority, name), fs.adminID, fs.adminGroup, 0444)
}

func (fs n1AuthorityFiles) verifyMarker(raw []byte) bool {
	original, err := readN1File(filepath.Join(fs.install, "registration"), fs.adminID, fs.adminGroup, 0444)
	return err == nil && bytes.Equal(original, []byte(draftDigest(raw)))
}
