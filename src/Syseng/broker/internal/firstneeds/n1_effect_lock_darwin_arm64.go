//go:build syseng_codebasegraph && darwin && arm64 && cgo

package firstneeds

/*
#include <errno.h>
#include <grp.h>
#include <pwd.h>
#include <string.h>
#include <sys/acl.h>

static int n1_effect_has_no_acl(int fd) {
	errno = 0;
	acl_t acl = acl_get_fd_np(fd, ACL_TYPE_EXTENDED);
	if (acl != NULL) {
		acl_entry_t entry;
		int empty = acl_get_entry(acl, ACL_FIRST_ENTRY, &entry) == -1 && errno == EINVAL;
		acl_free(acl);
		return empty;
	}
	return errno == ENOENT;
}

static int n1_effect_dedicated_group(void) {
	struct group *group = getgrnam("_syseng_test");
	if (group == NULL || group->gr_gid != 461) return 0;
	for (char **member = group->gr_mem; member != NULL && *member != NULL; member++)
		if (strcmp(*member, "_syseng_test") != 0 && strcmp(*member, "root") != 0) return 0;
	int valid = 1;
	setpwent();
	struct passwd *account;
	while ((account = getpwent()) != NULL)
		if (account->pw_uid != 0 && account->pw_uid != 461 && account->pw_gid == 461) {
			valid = 0;
			break;
		}
	endpwent();
	return valid;
}
*/
import "C"

import (
	"context"
	"errors"
	"os"
	"os/user"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

const (
	n1EffectDirectory = "/private/var/db/syseng-codebasegraph-needs"
	n1EffectFile      = "effect.lock"
	n1EffectBrokerUID = 461
	n1EffectBrokerGID = 461
)

var n1EffectAccountMu sync.Mutex

// N1LockID pins both the protected directory and its stable lock inode.
type N1LockID struct {
	ParentDev int32
	ParentIno uint64
	Dev       int32
	Ino       uint64
}

// InspectN1Lock returns the fixed installation lock identity to the broker or administrator.
func InspectN1Lock() (N1LockID, error) {
	if !n1EffectCallerAllowed(true) && !n1EffectCallerAllowed(false) {
		return N1LockID{}, errors.New("N1 effect lock inspection denied")
	}
	file, id, err := inspectN1EffectAt(n1EffectDirectory, nil, 0, n1EffectBrokerGID)
	if err != nil {
		return N1LockID{}, err
	}
	if err := file.Close(); err != nil {
		return N1LockID{}, err
	}
	return id, nil
}

// LockN1Effect holds the fixed policy lock until the returned release function runs.
func LockN1Effect(ctx context.Context, id N1LockID, exclusive bool) (func(), error) {
	if ctx == nil {
		return nil, errors.New("N1 effect lock requires a context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !n1EffectCallerAllowed(exclusive) {
		return nil, errors.New("N1 effect lock role denied")
	}
	release, err := lockN1EffectAt(ctx, n1EffectDirectory, id, exclusive, 0, n1EffectBrokerGID)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, err
	}
	if !n1EffectCallerAllowed(exclusive) {
		release()
		return nil, errors.New("N1 effect lock role changed")
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

func n1EffectRoleAllowed(uid, gid int, exclusive bool) bool {
	if exclusive {
		return uid == 0
	}
	return uid == n1EffectBrokerUID && gid == n1EffectBrokerGID
}

func n1EffectCallerAllowed(exclusive bool) bool {
	uid, gid := os.Geteuid(), os.Getegid()
	if !n1EffectRoleAllowed(uid, gid, exclusive) || !n1EffectServiceMember() {
		return false
	}
	if exclusive {
		return os.Getuid() == 0
	}
	return os.Getuid() == n1EffectBrokerUID && os.Getgid() == n1EffectBrokerGID
}

func n1EffectServiceMember() bool {
	account, err := user.LookupId("461")
	if err != nil || account.Username != "_syseng_test" || account.Gid != "461" {
		return false
	}
	namedAccount, err := user.Lookup("_syseng_test")
	if err != nil || namedAccount.Uid != "461" || namedAccount.Gid != "461" {
		return false
	}
	group, err := user.LookupGroupId("461")
	if err != nil || group.Name != "_syseng_test" || group.Gid != "461" {
		return false
	}
	namedGroup, err := user.LookupGroup("_syseng_test")
	if err != nil || namedGroup.Gid != "461" {
		return false
	}
	n1EffectAccountMu.Lock()
	dedicated := C.n1_effect_dedicated_group() != 0
	n1EffectAccountMu.Unlock()
	if !dedicated {
		return false
	}
	groups, err := account.GroupIds()
	if err != nil {
		return false
	}
	for _, gid := range groups {
		if gid == "461" {
			return true
		}
	}
	return false
}

func inspectN1EffectAt(dir string, expected *N1LockID, owner, group uint32) (*os.File, N1LockID, error) {
	dirFD, err := unix.Open(dir, unix.O_SEARCH|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, N1LockID{}, err
	}
	defer unix.Close(dirFD)

	var parent unix.Stat_t
	if err := unix.Fstat(dirFD, &parent); err != nil || !n1EffectDirectoryValid(&parent, owner, group) || !n1EffectNoACL(dirFD) {
		return nil, N1LockID{}, errors.New("N1 effect directory identity or permissions invalid")
	}
	var before unix.Stat_t
	if err := unix.Fstatat(dirFD, n1EffectFile, &before, unix.AT_SYMLINK_NOFOLLOW); err != nil || !n1EffectFileValid(&before, owner, group) {
		return nil, N1LockID{}, errors.New("N1 effect file identity or permissions invalid")
	}
	fd, err := unix.Openat(dirFD, n1EffectFile, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, N1LockID{}, err
	}
	keep := false
	defer func() {
		if !keep {
			_ = unix.Close(fd)
		}
	}()
	var opened, after unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil || !n1EffectFileValid(&opened, owner, group) || !n1EffectSameFile(&before, &opened) ||
		!n1EffectNoACL(fd) || unix.Fstatat(dirFD, n1EffectFile, &after, unix.AT_SYMLINK_NOFOLLOW) != nil || !n1EffectSameFile(&opened, &after) {
		return nil, N1LockID{}, errors.New("N1 effect file changed while opening")
	}
	id := N1LockID{ParentDev: int32(parent.Dev), ParentIno: parent.Ino, Dev: int32(opened.Dev), Ino: opened.Ino}
	if expected != nil && *expected != id {
		return nil, N1LockID{}, errors.New("N1 effect lock identity changed")
	}
	if !n1EffectDirectoryStillPinned(dir, &parent, owner, group) {
		return nil, N1LockID{}, errors.New("N1 effect directory changed while opening")
	}
	keep = true
	return os.NewFile(uintptr(fd), n1EffectFile), id, nil
}

func n1EffectDirectoryValid(st *unix.Stat_t, owner, group uint32) bool {
	return st.Mode == unix.S_IFDIR|0o710 && st.Uid == owner && st.Gid == group
}

func n1EffectFileValid(st *unix.Stat_t, owner, group uint32) bool {
	return st.Mode == unix.S_IFREG|0o440 && st.Uid == owner && st.Gid == group && st.Nlink == 1
}

func n1EffectSameFile(a, b *unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode && a.Uid == b.Uid && a.Gid == b.Gid && a.Nlink == b.Nlink && a.Ctim == b.Ctim
}

func n1EffectDirectoryStillPinned(path string, before *unix.Stat_t, owner, group uint32) bool {
	fd, err := unix.Open(path, unix.O_SEARCH|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if err != nil {
		return false
	}
	defer unix.Close(fd)
	var after unix.Stat_t
	return unix.Fstat(fd, &after) == nil && n1EffectDirectoryValid(&after, owner, group) &&
		after.Dev == before.Dev && after.Ino == before.Ino && after.Ctim == before.Ctim && n1EffectNoACL(fd)
}

func n1EffectNoACL(fd int) bool { return C.n1_effect_has_no_acl(C.int(fd)) != 0 }

func lockN1EffectAt(ctx context.Context, dir string, id N1LockID, exclusive bool, owner, group uint32) (func(), error) {
	if ctx == nil {
		return nil, errors.New("N1 effect lock requires a context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file, _, err := inspectN1EffectAt(dir, &id, owner, group)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		_ = file.Close()
		return nil, err
	}
	operation := unix.LOCK_SH
	if exclusive {
		operation = unix.LOCK_EX
	}
	for {
		if err := ctx.Err(); err != nil {
			_ = file.Close()
			return nil, err
		}
		err := unix.Flock(int(file.Fd()), operation|unix.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EAGAIN) {
			_ = file.Close()
			return nil, err
		}
		timer := time.NewTimer(5 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			_ = file.Close()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}

	var once sync.Once
	release := func() {
		once.Do(func() {
			_ = unix.Flock(int(file.Fd()), unix.LOCK_UN)
			_ = file.Close()
		})
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, err
	}
	check, _, err := inspectN1EffectAt(dir, &id, owner, group)
	if err != nil {
		release()
		return nil, err
	}
	if err := check.Close(); err != nil {
		release()
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, err
	}
	return release, nil
}
