//go:build syseng_codebasegraph && cgo

package broker

/*
#include <membership.h>
#include <uuid/uuid.h>
#include <sys/acl.h>
#include <stdlib.h>

static int permit_engineer_connect(const char *path) {
 uuid_t user;
 acl_t acl = acl_init(1);
 if (!acl) return 0;
 acl_entry_t entry;
 acl_permset_t perm;
 int ok = !mbr_uid_to_uuid(501,user) &&
          !acl_create_entry(&acl,&entry) &&
          !acl_set_tag_type(entry,ACL_EXTENDED_ALLOW) &&
          !acl_set_qualifier(entry,user) &&
          !acl_get_permset(entry,&perm) && !acl_clear_perms(perm) &&
          !acl_add_perm(perm,ACL_WRITE_DATA) && !acl_set_permset(entry,perm) &&
          !acl_set_link_np(path,ACL_TYPE_EXTENDED,acl);
 acl_free(acl);
 return ok;
}
*/
import "C"

import (
	"net"
	"os"
	"path/filepath"
	"unsafe"
)

// Only the installer-prepared role directory permits engineer traversal.
// Its owner creates a fresh socket and grants only connection access.
func ListenN1(review bool) (*net.UnixListener, error) {
	role, path := n1ControllerRole, n1EnrollmentSocket
	if review {
		role, path = n1BrokerRole, n1ReviewSocket
	}
	if n1CheckInstall() != nil || os.Geteuid() != role.uid || os.Getegid() != role.gid {
		return nil, errN1Link
	}
	token, err := n1SelfAuditToken()
	if err != nil {
		return nil, err
	}
	if _, err = n1PinEndpoint(token, role); err != nil {
		return nil, err
	}
	parent := filepath.Dir(path)
	if n1PrivateSocketDir(parent, uint32(role.uid)) == nil {
		return nil, errN1Link
	}
	if _, err = os.Lstat(path); !os.IsNotExist(err) {
		return nil, errN1Link
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: path})
	if err != nil {
		return nil, err
	}
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	if os.Chmod(path, 0600) != nil || C.permit_engineer_connect(name) == 0 {
		l.Close()
		return nil, errN1Link
	}
	if _, err = n1SocketFiles(parent, path, uint32(role.uid)); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}
