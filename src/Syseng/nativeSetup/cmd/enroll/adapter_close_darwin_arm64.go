//go:build syseng_enrollment && cgo

package main

import (
	"os"
)

func (l *listeners) finishImport(originals [4]*os.File, err error) error {
	for i, f := range originals {
		if f != nil && f.Close() != nil && err == nil {
			err = failure(launchRole(i), 9)
		}
	}
	if err != nil {
		l.close()
	}
	return err
}
