package modeladapter

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

type workerImage struct {
	file *os.File
	info os.FileInfo
}

func openWorkerImage(path string) (*workerImage, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("model worker executable must have an absolute path")
	}
	wide, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(wide, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open worker image", Path: path, Err: err}
	}
	file := os.NewFile(uintptr(h), path)
	info, err := file.Stat()
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	var native windows.ByHandleFileInformation
	err = windows.GetFileInformationByHandle(h, &native)
	if err != nil || !info.Mode().IsRegular() || native.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return nil, errors.Join(fmt.Errorf("worker image must be an ordinary file: %v", err), file.Close())
	}
	return &workerImage{file: file, info: info}, nil
}

func (i *workerImage) verify(process windows.Handle) error {
	path := make([]uint16, 32768)
	n := uint32(len(path))
	if err := windows.QueryFullProcessImageName(process, 0, &path[0], &n); err != nil {
		return fmt.Errorf("read suspended worker image: %w", err)
	}
	if n == 0 || n >= uint32(len(path)) {
		return errors.New("invalid suspended worker image path")
	}
	actual, err := os.Stat(windows.UTF16ToString(path[:n]))
	if err != nil {
		return err
	}
	if !os.SameFile(i.info, actual) {
		return errors.New("suspended worker image differs from the held executable")
	}
	return nil
}

// Hash the locked handle that remains open until the Job is drained.
// The earlier path lookup alone cannot exclude an intervening replacement.
func (i *workerImage) checkPin(expected string) error {
	digest := sha256.New()
	if _, err := io.Copy(digest, i.file); err != nil {
		return fmt.Errorf("hash held Windows worker: %w", err)
	}
	if hex.EncodeToString(digest.Sum(nil)) != expected {
		return errors.New("Windows worker executable does not match its pin")
	}
	return nil
}
