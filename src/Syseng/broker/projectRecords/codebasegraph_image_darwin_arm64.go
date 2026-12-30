//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"golang.org/x/sys/unix"
)

type n1RoleFile struct {
	Device int32
	Inode  uint64
	Hash   string
}

func n1RoleIdentity(path string, uid int) (n1RoleFile, error) {
	var before, after unix.Stat_t
	if unix.Lstat(path, &before) != nil || before.Mode != unix.S_IFREG|0555 || int(before.Uid) != uid ||
		before.Nlink != 1 || !noManagedACL(path) {
		return n1RoleFile{}, errInstallation
	}
	hash, err := first.PilotFileCodeHash(path)
	if err != nil || hash == "" || unix.Lstat(path, &after) != nil || before.Ino != after.Ino || before.Dev != after.Dev || before.Ctim != after.Ctim {
		return n1RoleFile{}, errInstallation
	}
	return n1RoleFile{before.Dev, before.Ino, hash}, nil
}
