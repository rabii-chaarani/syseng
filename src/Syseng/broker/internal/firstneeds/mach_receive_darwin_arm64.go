//go:build cgo

package firstneeds

/*
#cgo LDFLAGS: -framework Security -framework Foundation
#include "mach.h"
*/
import "C"
import (
	"context"
	"crypto/hmac"
	"time"
	"unsafe"
)

func (w *machWire) receive(ctx context.Context, kind byte) ([]byte, error) {
	deadline, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	return w.receiveUntil(deadline, kind, false)
}

// N1 idle waits live for the caller's session; legacy challenges keep their fixed bound.
func (w *machWire) receiveN1(ctx context.Context, kind byte) ([]byte, error) {
	return w.receiveUntil(ctx, kind, true)
}

func (w *machWire) receiveN1Hello(ctx context.Context, kind byte) ([]byte, error) {
	return w.receiveUntil(ctx, kind, false)
}

func (w *machWire) receiveUntil(ctx context.Context, kind byte, checkLive bool) ([]byte, error) {
	for w.port != nil && ctx.Err() == nil {
		if checkLive && !w.live() {
			return nil, ErrUnverified
		}
		var ptr unsafe.Pointer
		n := C.lane_read(w.port, &ptr)
		if n == 0 {
			continue
		}
		if n < 0 {
			return nil, ErrUnverified
		}
		data := C.GoBytes(ptr, n)
		C.free(ptr)
		if ctx.Err() != nil || len(data) < 32 || !hmac.Equal(data[:32], w.mac(kind, data[32:])) || checkLive && !w.live() {
			return nil, ErrUnverified
		}
		w.counter++
		return data[32:], nil
	}
	return nil, ErrUnverified
}
