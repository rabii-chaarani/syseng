//go:build darwin && arm64

package broker

import (
	"errors"
	"os"
	"path/filepath"
)

func validateNativeSourcePaths(cfg NativeGoSourceConfig) error {
	for _, path := range []string{cfg.ObservationSocket, cfg.DispatchSocket, cfg.RecordsPath, cfg.ScratchParent} {
		if !filepath.IsAbs(path) {
			return errors.New("native source enrollment paths must be absolute")
		}
	}
	for _, path := range []string{cfg.GitExecutable, cfg.SysMLExecutable} {
		if !nativeSourceExecutable(path) {
			return errors.New("native source tools require configured absolute executables")
		}
	}
	if cfg.Examination == nil && (!filepath.IsAbs(cfg.GoModule.ScratchRoot) || !nativeSourceExecutable(cfg.GoModule.Executable)) {
		return errors.New("native Go source requires absolute scratch and executable paths")
	}
	return nil
}

func nativeSourceExecutable(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}
