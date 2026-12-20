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
	for w.port != nil && deadline.Err() == nil {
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
		if deadline.Err() != nil || len(data) < 32 || !hmac.Equal(data[:32], w.mac(kind, data[32:])) {
			return nil, ErrUnverified
		}
		w.counter++
		return data[32:], nil
	}
	return nil, ErrUnverified
}
