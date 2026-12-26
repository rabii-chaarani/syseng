//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"io"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"golang.org/x/sys/unix"
)

func installedN1Object(fd int, mode uint16) (unix.Stat_t, bool) {
	var st unix.Stat_t
	err := unix.Fstat(fd, &st)
	return st, err == nil && st.Uid == 0 && st.Gid == 0 && st.Mode == mode
}

const n1DisplayDirectory = "private"

func readN1Patch() ([]byte, error) {
	const flags = unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_CLOEXEC | unix.O_NONBLOCK
	dir, err := unix.Open("/private/var/db/syseng-codebasegraph-install", flags|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(dir)
	if _, ok := installedN1Object(dir, unix.S_IFDIR|0755); !ok {
		return nil, errN1Unavailable
	}
	if !broker.N1PrivateDisplay() {
		return nil, errN1Unavailable
	}
	sub, err := unix.Openat(dir, n1DisplayDirectory, unix.O_SEARCH|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(sub)
	if _, ok := installedN1Object(sub, unix.S_IFDIR|0700); !ok {
		return nil, errN1Unavailable
	}
	fd, err := unix.Openat(sub, "N1.patch", flags, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), "N1.patch")
	defer f.Close()
	if st, ok := installedN1Object(fd, unix.S_IFREG|0444); !ok || st.Size != 938 || st.Nlink != 1 || !n1PlainPatch(f.Fd()) {
		return nil, errN1Unavailable
	}
	return io.ReadAll(io.LimitReader(f, 939))
}
