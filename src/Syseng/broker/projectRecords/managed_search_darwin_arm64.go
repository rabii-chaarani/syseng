//go:build cgo

package projectRecords

/*
#include <stdlib.h>
#include <errno.h>
#include <sys/acl.h>
#include <membership.h>
#include <uuid/uuid.h>

static int sole_search(acl_entry_t entry, uid_t uid, const char *pin) {
    acl_tag_t tag;
    acl_permset_mask_t mask;
    acl_flagset_t flags;
    if (acl_get_tag_type(entry,&tag) || tag != ACL_EXTENDED_ALLOW ||
        acl_get_permset_mask_np(entry,&mask) || mask != ACL_SEARCH ||
        acl_get_flagset_np(entry,&flags)) return 0;
    acl_flag_t forbidden[] = { ACL_ENTRY_INHERITED, ACL_ENTRY_FILE_INHERIT,
        ACL_ENTRY_DIRECTORY_INHERIT, ACL_ENTRY_LIMIT_INHERIT, ACL_ENTRY_ONLY_INHERIT };
    for (size_t i=0; i<sizeof(forbidden)/sizeof(forbidden[0]); i++)
        if (acl_get_flag_np(flags,forbidden[i]) != 0) return 0;
    uuid_t currently, expected;
    if (mbr_uid_to_uuid(uid,currently)) return 0;
    if (*pin && (uuid_parse(pin,expected) || uuid_compare(expected,currently))) return 0;
    void *subject=acl_get_qualifier(entry);
    if (!subject) return 0;
    int same=uuid_compare(currently,subject)==0;
    acl_free(subject);
    return same;
}
static int search_only(const char *path, uid_t uid, const char *pin) {
    acl_t acl=acl_get_link_np(path,ACL_TYPE_EXTENDED);
    if (!acl) return 0;
    acl_entry_t entry;
    int ok=acl_get_entry(acl,ACL_FIRST_ENTRY,&entry)==0 &&
        sole_search(entry,uid,pin) &&
        acl_get_entry(acl,ACL_NEXT_ENTRY,&entry)==-1 && errno==EINVAL;
    acl_free(acl);
    return ok;
}
*/
import "C"

import "unsafe"

func controllerSearchOnly(path string, uid int, expected string) bool {
	name, pin := C.CString(path), C.CString(expected)
	defer C.free(unsafe.Pointer(name))
	defer C.free(unsafe.Pointer(pin))
	return C.search_only(name, C.uid_t(uid), pin) != 0
}
