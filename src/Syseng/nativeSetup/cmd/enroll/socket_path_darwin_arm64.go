//go:build syseng_enrollment && cgo

package main

import (
	"bytes"
)

func pathname(b []byte, capacity int) (string, error) {
	i := bytes.IndexByte(b, 0)
	if i < 0 {
		i = len(b)
	}
	if i == 0 || i >= capacity || len(bytes.Trim(b[i:], "\x00")) != 0 {
		return "", errRefused
	}
	if len(b) != i && len(b) != i+1 && len(b) != capacity {
		return "", errRefused
	}
	return string(b[:i]), nil
}
