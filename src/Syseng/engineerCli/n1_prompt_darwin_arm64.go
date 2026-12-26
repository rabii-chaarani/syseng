//go:build syseng_codebasegraph && cgo

package engineerCli

/*
#cgo CFLAGS: -fblocks -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework LocalAuthentication
#include <stdlib.h>
int n1_cancel_key(unsigned short);
int n1_stage_selected(long);
int n1_prompt(const char *patch, int cancel_fd);
*/
import "C"
import (
	"context"
	"os"
	"unsafe"
)

// The installed entry invokes this on the locked application main thread.
func nativeN1Prompt(ctx context.Context, patch []byte) bool {
	r, w, err := os.Pipe()
	if err != nil {
		return false
	}
	defer r.Close()
	defer w.Close()
	stop := context.AfterFunc(ctx, func() { w.Close() })
	defer stop()
	text := C.CString(string(patch))
	defer C.free(unsafe.Pointer(text))
	return C.n1_prompt(text, C.int(r.Fd())) == 1 && ctx.Err() == nil
}

func cancelKey(key uint16) bool     { return C.n1_cancel_key(C.ushort(key)) != 0 }
func stageSelected(choice int) bool { return C.n1_stage_selected(C.long(choice)) != 0 }

// Separate from RunUnixReview. No command arguments, decision or policy
// bytes come from the agent or the environment.
func requestN1Consent(ctx context.Context, s *n1Enrollment) error {
	if s == nil || ctx == nil || os.Geteuid() != 501 || os.Getegid() != 20 {
		return errN1Unavailable
	}
	if _, ok := ctx.Deadline(); !ok {
		return errN1Unavailable
	}
	patch, err := readN1Patch()
	if err != nil {
		return errN1Unavailable
	}
	return s.confirm(ctx, patch, nativeN1Prompt)
}
