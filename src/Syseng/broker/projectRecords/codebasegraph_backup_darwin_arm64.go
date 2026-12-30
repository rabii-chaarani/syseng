//go:build syseng_codebasegraph && cgo

package projectRecords

/*
#cgo LDFLAGS: -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>

static int n1_excluded(const char *path) {
    CFURLRef url = CFURLCreateFromFileSystemRepresentation(NULL, (const UInt8 *)path, strlen(path), true);
    if (!url) return 0;
    CFTypeRef value = NULL;
    int ok = CFURLCopyResourcePropertyForKey(url, kCFURLIsExcludedFromBackupKey, &value, NULL)
        && value && CFEqual(value,kCFBooleanTrue);
    if (value) CFRelease(value);
    CFRelease(url);
    return ok;
}
*/
import "C"
import "unsafe"

func excludedN1Directory(path string) bool {
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	return C.n1_excluded(p) != 0
}
