package modeladapter

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func standaloneDesignSourcePaths(files []bc.SourceFile) ([]string, []string) {
	if len(files) == 0 {
		return nil, []string{"OpenSysML model is invalid at source list: no SysML sources were supplied"}
	}
	paths := make([]string, 0, len(files))
	for i, file := range files {
		path, err := standaloneDesignSafePath(file.Path)
		if err != nil {
			return nil, []string{formatContractSetupDiagnostic(fmt.Sprintf("source %d", i+1), contractSetupValidationDiagnostic{}, "source path is unsafe")}
		}
		if standaloneDesignPathCollides(paths, path) {
			return nil, []string{formatContractSetupDiagnostic(path, contractSetupValidationDiagnostic{}, "source path collides after normalization")}
		}
		if strings.TrimSpace(file.Contents) == "" {
			return nil, []string{formatContractSetupDiagnostic(path, contractSetupValidationDiagnostic{}, "SysML source is empty")}
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func standaloneDesignSafePath(value string) (string, error) {
	if !utf8.ValidString(value) || strings.IndexFunc(value, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return "", errors.New("unsafe SysML path")
	}
	return cleanModelPath(value)
}

func standaloneDesignPathCollides(paths []string, path string) bool {
	for _, prior := range paths {
		if strings.EqualFold(filepath.ToSlash(prior), filepath.ToSlash(path)) {
			return true
		}
	}
	return false
}
