//go:build cgo

package projectRecords

/*
#include <errno.h>
#include <stdlib.h>
#include <sys/acl.h>

// Mode bits alone do not describe macOS access. Accept no ACL or only
// restrictive deny entries (for example the home directory delete ACL).
static int no_grant(const char *path, int allow_deny) {
    acl_t acl = acl_get_link_np(path, ACL_TYPE_EXTENDED);
    if (!acl) return errno == ENOENT;
    acl_entry_t entry;
    acl_tag_t tag;
    int which = ACL_FIRST_ENTRY;
    int valid = 0;
    while (acl_get_entry(acl, which, &entry) == 0) {
        if (!allow_deny || acl_get_tag_type(entry, &tag) != 0 || tag != ACL_EXTENDED_DENY) goto done;
        which = ACL_NEXT_ENTRY;
    }
    valid = which == ACL_NEXT_ENTRY && errno == EINVAL;
done:
    acl_free(acl);
    return valid;
}
*/
import "C"

import "unsafe"

func noManagedGrant(path string) bool {
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	return C.no_grant(name, 1) != 0
}

func noManagedACL(path string) bool {
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	return C.no_grant(name, 0) != 0
}
