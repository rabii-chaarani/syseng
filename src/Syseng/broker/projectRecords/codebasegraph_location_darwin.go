package projectRecords

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	pilotRoot     = "/private/var/db/syseng-codebasegraph-needs"
	pilotRecords  = pilotRoot + "/records/state.sqlite"
	pilotProject  = "codebaseGraph"
	pilotSnapshot = "9321292cea1465f13df0dedb8ce00f8c04e05b57"
	pilotEntry    = "model/system_model.sysml"
)

func reservedManagedStore(name string) bool {
	if name == "" {
		return false
	}
	if insidePilot(filepath.Clean(name)) {
		return true
	}
	dir := "/"
	if !filepath.IsAbs(name) {
		cwd, err := os.Getwd()
		if err != nil {
			return true
		}
		dir, err = filepath.EvalSymlinks(cwd)
		if err != nil {
			return true
		}
	}
	// Match SQLite's filesystem order. Cleaning a parent segment before
	// resolving the preceding link could check a different destination.
	for _, part := range strings.Split(name, "/") {
		switch part {
		case "", ".":
			continue
		case "..":
			dir = filepath.Dir(dir)
		default:
			dir = filepath.Join(dir, part)
			info, err := os.Lstat(dir)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return true
			}
			if info.Mode()&os.ModeSymlink != 0 {
				dir, err = filepath.EvalSymlinks(dir)
				if err != nil {
					return true
				}
			}
		}
	}
	return insidePilot(dir)
}
func insidePilot(path string) bool {
	path = strings.ToLower(path)
	path = strings.TrimPrefix(path, "/system/volumes/data")
	if strings.HasPrefix(path, "/var/") {
		path = "/private" + path
	}
	const diagnostic = "/private/var/db/syseng-native-test-407"
	return path == pilotRoot || strings.HasPrefix(path, pilotRoot+"/") || codebaseGraphBuild && (path == diagnostic || strings.HasPrefix(path, diagnostic+"/"))
}

// CheckOrdinaryStorePath checks the filename used by SQLite, including relative and percent-encoded
// file URIs. The ordinary service and policy pool have separate SQL options.
func CheckOrdinaryStorePath(dsn string) error {
	name, _, _ := strings.Cut(dsn, "?")
	if source, ok := strings.CutPrefix(name, "file:"); ok {
		source, _, _ = strings.Cut(source, "#")
		decoded, err := url.PathUnescape(source)
		if err != nil || strings.ContainsRune(decoded, 0) {
			return errors.New("invalid SQLite file URI")
		}
		name = strings.TrimPrefix(decoded, "//localhost/")
		if name != decoded {
			name = "/" + name
		}
	}
	if reservedManagedStore(name) {
		return errors.New("managed records require the protected opener")
	}
	return nil
}
