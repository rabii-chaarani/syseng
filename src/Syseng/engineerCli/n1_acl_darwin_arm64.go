//go:build syseng_codebasegraph && cgo

package engineerCli

/*
#include <errno.h>
#include <sys/acl.h>

static int n1_plain_patch(int fd) {
    acl_t acl = acl_get_fd_np(fd, ACL_TYPE_EXTENDED);
    if (!acl) return errno == ENOENT;
    acl_entry_t first;
    int empty = acl_get_entry(acl, ACL_FIRST_ENTRY, &first) == -1 && errno == EINVAL;
    acl_free(acl);
    return empty;
}
*/
import "C"

func n1PlainPatch(fd uintptr) bool { return C.n1_plain_patch(C.int(fd)) != 0 }
