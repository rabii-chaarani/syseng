//go:build (syseng_codebasegraph || syseng_pilot) && cgo && darwin && arm64

package firstneeds

/*
#cgo CFLAGS: -DSYSENG_ROLE_IDENTITY
#cgo syseng_pilot CFLAGS: -DSYSENG_PILOT
#cgo LDFLAGS: -framework Security -framework Foundation
#include <libproc.h>
#include <sys/proc.h>
#include <sys/types.h>
#include <stdlib.h>
#include <Security/Security.h>
#include <CoreFoundation/CoreFoundation.h>
#include <string.h>

static int pilot_hash(CFDictionaryRef info, void *out) {
    CFDataRef hash = CFDictionaryGetValue(info, kSecCodeInfoUnique);
    if (!hash || CFDataGetLength(hash) != 20) return 0;
    memcpy(out, CFDataGetBytePtr(hash), 20);
    return 1;
}

extern uint64_t pilot_started(pid_t, uid_t, gid_t *);

static int pilot_process_identity(pid_t pid, uid_t uid, gid_t gid, char *path, size_t cap, void *out, uint64_t *stamp) {
    gid_t actual = 0;
    *stamp = pilot_started(pid, uid, &actual);
    if (!*stamp || actual != gid) return 0;
    int path_len = proc_pidpath(pid, path, (uint32_t)cap);
    if (path_len <= 0 || (size_t)path_len >= cap) return 0;
    SecCodeRef code = NULL;
    CFDictionaryRef signing = NULL;
    CFNumberRef pid_number = CFNumberCreate(kCFAllocatorDefault, kCFNumberSInt32Type, &pid);
    if (!pid_number) return 0;
    const void *keys[] = { kSecGuestAttributePid };
    const void *values[] = { pid_number };
    CFDictionaryRef attributes = CFDictionaryCreate(kCFAllocatorDefault, keys, values, 1,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    CFRelease(pid_number);
    if (!attributes) return 0;
    OSStatus lookup = SecCodeCopyGuestWithAttributes(NULL, attributes, kSecCSDefaultFlags, &code);
    CFRelease(attributes);
    if (lookup != errSecSuccess) return 0;
    OSStatus status = SecCodeCopySigningInformation(code, kSecCSSigningInformation, &signing);
    CFRelease(code);
    int ok = status == errSecSuccess && pilot_hash(signing, out);
    if (signing) CFRelease(signing);
    return ok && *stamp == pilot_started(pid, uid, &actual) && actual == gid;
}

static int pilot_file_hash(const char *path, void *out) {
    CFURLRef url = CFURLCreateFromFileSystemRepresentation(kCFAllocatorDefault, (const UInt8 *)path, strlen(path), false);
    if (!url) return 0;
    SecStaticCodeRef code = NULL;
    CFDictionaryRef signing = NULL;
    OSStatus status = SecStaticCodeCreateWithPath(url, kSecCSDefaultFlags, &code);
    CFRelease(url);
    if (status != errSecSuccess) return 0;
    status = SecCodeCopySigningInformation(code, kSecCSSigningInformation, &signing);
    CFRelease(code);
    int ok = status == errSecSuccess && pilot_hash(signing, out);
    if (signing) CFRelease(signing);
    return ok;
}
*/
import "C"

import (
	"encoding/hex"
	"unsafe"
)

func PilotProcessIdentity(pid, uid, gid int) (PilotProcess, error) {
	if pid < 2 || uid < 0 || gid < 0 {
		return PilotProcess{}, ErrUnverified
	}
	var path [4096]C.char
	var hash [20]byte
	var stamp C.uint64_t
	if C.pilot_process_identity(C.pid_t(pid), C.uid_t(uid), C.gid_t(gid), &path[0], C.size_t(len(path)), unsafe.Pointer(&hash[0]), &stamp) == 0 {
		return PilotProcess{}, ErrUnverified
	}
	return PilotProcess{PID: pid, UID: uid, GID: gid, Lifetime: uint64(stamp), CodeHash: hex.EncodeToString(hash[:]), Path: C.GoString(&path[0])}, nil
}

func PilotFileCodeHash(path string) (string, error) {
	var hash [20]byte
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	if C.pilot_file_hash(cpath, unsafe.Pointer(&hash[0])) == 0 {
		return "", ErrUnverified
	}
	return hex.EncodeToString(hash[:]), nil
}
