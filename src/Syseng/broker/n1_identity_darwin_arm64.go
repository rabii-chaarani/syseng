//go:build syseng_codebasegraph && darwin && arm64 && cgo

package broker

/*
#cgo LDFLAGS: -framework CoreFoundation -framework Security -framework SystemConfiguration
#include <CoreFoundation/CoreFoundation.h>
#include <SystemConfiguration/SystemConfiguration.h>
#include <Security/AuthSession.h>
#include <bsm/libbsm.h>
#include <mach/mach.h>
#include <membership.h>
#include <sys/acl.h>
#include <uuid/uuid.h>
#include <errno.h>
#include <stdlib.h>
#include <string.h>

static int n1_self_audit_token(uint32_t *out) {
    audit_token_t token = {0};
    mach_msg_type_number_t count = TASK_AUDIT_TOKEN_COUNT;
    if (task_info(mach_task_self(), TASK_AUDIT_TOKEN, (task_info_t)&token, &count) != KERN_SUCCESS ||
        count != TASK_AUDIT_TOKEN_COUNT) return 0;
    memcpy(out, &token, sizeof token);
    return 1;
}

static int n1_console_engineer(void) {
    uid_t uid = (uid_t)-1;
    CFStringRef user = SCDynamicStoreCopyConsoleUser(NULL, &uid, NULL);
    if (!user) return 0;
    CFRelease(user);
    return uid == 501;
}

static int n1_graphical_local_session(uint32_t session) {
    SessionAttributeBits attributes = 0;
    if (session == noSecuritySession || SessionGetInfo((SecuritySessionId)session, NULL, &attributes) != errSessionSuccess)
        return 0;
    return (attributes & sessionHasGraphicAccess) && !(attributes & sessionIsRemote) && !(attributes & sessionIsRoot);
}

static int n1_no_grant_acl(const char *path) {
    acl_t acl = acl_get_link_np(path, ACL_TYPE_EXTENDED);
    if (!acl) return errno == ENOENT;
    acl_entry_t entry;
    acl_tag_t tag;
    int which = ACL_FIRST_ENTRY;
    int next = acl_get_entry(acl, which, &entry);
    if (next != 0) {
        int empty = next == -1 && errno == EINVAL;
        acl_free(acl);
        return empty;
    }
    while (next == 0) {
        if (acl_get_tag_type(entry, &tag) != 0 || tag != ACL_EXTENDED_DENY) {
            acl_free(acl);
            return 0;
        }
        which = ACL_NEXT_ENTRY;
        next = acl_get_entry(acl, which, &entry);
    }
    int valid = next == -1 && errno == EINVAL;
    acl_free(acl);
    return valid;
}

static int n1_exact_acl(const char *path, uid_t uid, acl_permset_mask_t permissions) {
    acl_t acl = acl_get_link_np(path, ACL_TYPE_EXTENDED);
    if (!acl) return 0;
    acl_entry_t entry, extra;
    acl_tag_t tag;
    acl_permset_mask_t mask = 0;
    acl_flagset_t flags;
    void *qualifier = NULL;
    uuid_t expected;
    int ok = 0;
    if (acl_get_entry(acl, ACL_FIRST_ENTRY, &entry) != 0 ||
        acl_get_tag_type(entry, &tag) != 0 || tag != ACL_EXTENDED_ALLOW ||
        acl_get_permset_mask_np(entry, &mask) != 0 || mask != permissions ||
        acl_get_flagset_np(entry, &flags) != 0 ||
        acl_get_flag_np(flags, ACL_ENTRY_INHERITED) != 0 ||
        acl_get_flag_np(flags, ACL_ENTRY_FILE_INHERIT) != 0 ||
        acl_get_flag_np(flags, ACL_ENTRY_DIRECTORY_INHERIT) != 0 ||
        acl_get_flag_np(flags, ACL_ENTRY_LIMIT_INHERIT) != 0 ||
        acl_get_flag_np(flags, ACL_ENTRY_ONLY_INHERIT) != 0) goto done;
    if (mbr_uid_to_uuid(uid, expected)) goto done;
    qualifier = acl_get_qualifier(entry);
    if (!qualifier || uuid_compare(expected, qualifier) != 0) goto done;
    errno = 0;
    if (acl_get_entry(acl, ACL_NEXT_ENTRY, &extra) == 0 || errno != EINVAL) goto done;
    ok = 1;
done:
    if (qualifier) acl_free(qualifier);
    acl_free(acl);
    return ok;
}
*/
import "C"

import (
	"encoding/hex"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

const (
	n1EnrollmentSocket = n1SocketDirectory + "/enroll.sock"
	n1InstallRoot      = "/private/var/db/syseng-codebasegraph-install"
	n1ControllerImage  = "/private/var/db/syseng-codebasegraph-install/controller"
	n1EngineerImage    = "/private/var/db/syseng-codebasegraph-install/engineer"
	n1SocketDirectory  = "/private/var/db/syseng-codebasegraph-install/run"
)

type n1Role struct {
	uid  int
	gid  int
	path string
}

type n1PinnedEndpoint struct {
	role    n1Role
	token   darwinAuditToken
	process first.PilotProcess
	image   os.FileInfo
}

type n1SocketPin struct {
	root      os.FileInfo
	directory os.FileInfo
	socket    os.FileInfo
}

func pinN1Peer(conn *net.UnixConn, server bool) (func() bool, error) {
	_, check, err := pinN1Service(conn, server, n1ControllerRole, n1EnrollmentSocket)
	return check, err
}

func pinN1Service(conn *net.UnixConn, server bool, role n1Role, path string) (n1PinnedEndpoint, func() bool, error) {
	if conn == nil {
		return n1PinnedEndpoint{}, nil, errors.New("N1 enrollment connection is unavailable")
	}
	localRole, peerRole := n1EngineerRole, role
	if server {
		localRole, peerRole = role, n1EngineerRole
	}
	if !n1ConsoleEngineer() {
		return n1PinnedEndpoint{}, nil, errors.New("N1 console engineer is unavailable")
	}
	if err := n1CheckInstall(); err != nil {
		return n1PinnedEndpoint{}, nil, err
	}
	localToken, err := n1SelfAuditToken()
	if err != nil {
		return n1PinnedEndpoint{}, nil, err
	}
	peerToken, err := darwinUnixPeerToken(conn)
	if err != nil {
		return n1PinnedEndpoint{}, nil, err
	}
	local, err := n1PinEndpoint(localToken, localRole)
	if err != nil {
		return n1PinnedEndpoint{}, nil, err
	}
	peer, err := n1PinEndpoint(peerToken, peerRole)
	if err != nil {
		return n1PinnedEndpoint{}, nil, err
	}
	socket, err := n1PinSocket(conn, server, path, uint32(role.uid))
	if err != nil {
		return n1PinnedEndpoint{}, nil, err
	}
	verify := func() bool {
		if !n1ConsoleEngineer() || n1CheckInstall() != nil || !n1SocketStillPinned(conn, server, path, uint32(role.uid), socket) {
			return false
		}
		currentLocal, err := n1SelfAuditToken()
		if err != nil || !n1EndpointStillPinned(currentLocal, local) {
			return false
		}
		currentPeer, err := darwinUnixPeerToken(conn)
		return err == nil && n1EndpointStillPinned(currentPeer, peer)
	}
	if !verify() {
		return n1PinnedEndpoint{}, nil, errors.New("N1 enrollment endpoints are not pinned")
	}
	return peer, verify, nil
}

var (
	n1ControllerRole = n1Role{uid: 462, gid: 462, path: n1ControllerImage}
	n1EngineerRole   = n1Role{uid: 501, gid: 20, path: n1EngineerImage}
)

func n1SelfAuditToken() (darwinAuditToken, error) {
	var token darwinAuditToken
	if C.n1_self_audit_token((*C.uint32_t)(unsafe.Pointer(&token[0]))) == 0 {
		return token, errors.New("N1 local audit token is unavailable")
	}
	runtime.KeepAlive(&token)
	return token, nil
}

func n1ConsoleEngineer() bool { return C.n1_console_engineer() != 0 }

func n1PinEndpoint(token darwinAuditToken, role n1Role) (n1PinnedEndpoint, error) {
	process, err := n1ProcessIdentity(token, role)
	if err != nil {
		return n1PinnedEndpoint{}, errors.New("N1 process identity is not the installed role")
	}
	image, err := n1RoleImageInfo(role, process.CodeHash)
	if err != nil {
		return n1PinnedEndpoint{}, errors.New("N1 process identity is not the installed role")
	}
	return n1PinnedEndpoint{role: role, token: token, process: process, image: image}, nil
}

func n1EndpointStillPinned(token darwinAuditToken, expected n1PinnedEndpoint) bool {
	if token != expected.token {
		return false
	}
	process, err := n1ProcessIdentity(token, expected.role)
	if err != nil || process != expected.process {
		return false
	}
	image, err := n1RoleImageInfo(expected.role, process.CodeHash)
	return err == nil && os.SameFile(expected.image, image)
}

func n1ProcessIdentity(token darwinAuditToken, role n1Role) (first.PilotProcess, error) {
	if token[5] <= 1 || token[1] != uint32(role.uid) || token[2] != uint32(role.gid) ||
		token[3] != uint32(role.uid) || token[4] != uint32(role.gid) || token[7] == 0 {
		return first.PilotProcess{}, errors.New("N1 audit token role does not match")
	}
	if (role == n1EngineerRole || role == n1BridgeRole) && !n1GraphicalLocalEngineer(token) {
		return first.PilotProcess{}, errors.New("N1 engineer audit session is unavailable")
	}
	process, err := first.PilotProcessIdentity(int(token[5]), role.uid, role.gid)
	if err != nil || process.Path != role.path {
		return first.PilotProcess{}, errors.New("N1 process image path does not match")
	}
	if !n1AuditTokenImageMatches(token, process.CodeHash) {
		return first.PilotProcess{}, errors.New("N1 running image signature is invalid")
	}
	return process, nil
}

func n1GraphicalLocalEngineer(token darwinAuditToken) bool {
	return token[0] == 501 && token[1] == 501 && token[3] == 501 && token[6] != 0 &&
		C.n1_graphical_local_session(C.uint32_t(token[6])) != 0
}

func n1AuditTokenImageMatches(token darwinAuditToken, codeHash string) bool {
	decoded, err := hex.DecodeString(codeHash)
	if err != nil || len(decoded) != 20 {
		return false
	}
	var hash [20]byte
	copy(hash[:], decoded)
	return (&DarwinUnixPeerResolver{imageHash: hash}).checkImage(token) == nil
}

func n1CheckInstall() error {
	for _, path := range []string{"/", "/private", "/private/var", "/private/var/db", n1InstallRoot} {
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 ||
			!info.IsDir() || info.Mode().Perm()&0o022 != 0 || !n1NoGrantACL(path) {
			return errors.New("N1 install path is not protected")
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || stat.Uid != 0 || stat.Gid != 0 {
			return errors.New("N1 install path is not root controlled")
		}
	}
	root, err := os.Lstat(n1InstallRoot)
	if err != nil || root.Mode().Perm() != 0o755 || root.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
		return errors.New("N1 install root mode is invalid")
	}
	if _, err := n1RoleImageInfo(n1ControllerRole, ""); err != nil {
		return errors.New("N1 installed role images are not protected")
	}
	if _, err := n1RoleImageInfo(n1EngineerRole, ""); err != nil {
		return errors.New("N1 installed role images are not protected")
	}
	return nil
}

func n1RoleImageInfo(role n1Role, runningHash string) (os.FileInfo, error) {
	info, err := os.Lstat(role.path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o555 ||
		info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 || !n1NoGrantACL(role.path) {
		return nil, errors.New("N1 installed role image is not protected")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != 0 || stat.Gid != 0 || stat.Nlink != 1 {
		return nil, errors.New("N1 installed role image is not root controlled")
	}
	if runningHash != "" {
		fileHash, err := first.PilotFileCodeHash(role.path)
		if err != nil || fileHash != runningHash {
			return nil, errors.New("N1 running image differs from the installed image")
		}
	}
	return info, nil
}

func n1PinSocket(conn *net.UnixConn, server bool, path string, uid uint32) (n1SocketPin, error) {
	if !n1ConnectionUsesSocket(conn, server, path) {
		return n1SocketPin{}, errors.New("N1 enrollment connection uses the wrong socket")
	}
	return n1SocketFiles(filepath.Dir(path), path, uid)
}

func n1PrivateSocketDir(parent string, uid uint32) os.FileInfo {
	directory, err := os.Lstat(parent)
	if err != nil || !directory.IsDir() || directory.Mode()&os.ModeSymlink != 0 || directory.Mode().Perm() != 0o700 || !n1ExactACL(parent, true) {
		return nil
	}
	directoryStat, ok := directory.Sys().(*syscall.Stat_t)
	if !ok || directoryStat.Uid != uid || directoryStat.Gid != uid {
		return nil
	}
	return directory
}

func n1SocketFiles(parent, path string, uid uint32) (n1SocketPin, error) {
	directory := n1PrivateSocketDir(parent, uid)
	if directory == nil {
		return n1SocketPin{}, errN1Link
	}
	socket, err := os.Lstat(path)
	if err != nil || socket.Mode()&os.ModeSocket == 0 || socket.Mode()&os.ModeSymlink != 0 || socket.Mode().Perm() != 0o600 || !n1ExactACL(path, false) {
		return n1SocketPin{}, errors.New("N1 private socket is not protected")
	}
	socketStat, ok := socket.Sys().(*syscall.Stat_t)
	if !ok || socketStat.Uid != uid || socketStat.Gid != uid || socketStat.Nlink != 1 {
		return n1SocketPin{}, errors.New("N1 private socket owner is invalid")
	}
	root, err := os.Lstat(n1InstallRoot)
	if err != nil {
		return n1SocketPin{}, errors.New("N1 private socket root is unavailable")
	}
	return n1SocketPin{root: root, directory: directory, socket: socket}, nil
}

func n1SocketStillPinned(conn *net.UnixConn, server bool, path string, uid uint32, expected n1SocketPin) bool {
	current, err := n1PinSocket(conn, server, path, uid)
	return err == nil && os.SameFile(expected.root, current.root) && os.SameFile(expected.directory, current.directory) &&
		os.SameFile(expected.socket, current.socket)
}

func n1ConnectionUsesSocket(conn *net.UnixConn, server bool, path string) bool {
	local, localOK := conn.LocalAddr().(*net.UnixAddr)
	remote, remoteOK := conn.RemoteAddr().(*net.UnixAddr)
	if !localOK || !remoteOK {
		return false
	}
	if server {
		return filepath.Clean(local.Name) == path
	}
	return filepath.Clean(remote.Name) == path
}

func n1NoGrantACL(path string) bool {
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	return C.n1_no_grant_acl(name) != 0
}

func n1ExactACL(path string, directory bool) bool {
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	permissions := C.acl_permset_mask_t(C.ACL_WRITE_DATA)
	if directory {
		permissions = C.acl_permset_mask_t(C.ACL_SEARCH)
	}
	return C.n1_exact_acl(name, C.uid_t(501), permissions) != 0
}
