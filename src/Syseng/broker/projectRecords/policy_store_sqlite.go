package projectRecords

import (
	"errors"
	"net/url"
	"path/filepath"
	"strings"
)

func policySQLiteURL(path string) (string, error) {
	if path == ":memory:" {
		path = "file::memory:?mode=memory&cache=shared"
	}
	if !strings.HasPrefix(path, "file:") {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		local := filepath.ToSlash(absolute)
		// A Windows drive belongs in the URI path, never in the authority.
		if filepath.VolumeName(absolute) != "" && !strings.HasPrefix(local, "/") {
			local = "/" + local
		}
		path = (&url.URL{Scheme: "file", Path: local}).String()
	}
	uri, err := url.Parse(path)
	if err != nil || uri.Scheme != "file" {
		return "", errors.New("invalid SQLite file URI")
	}
	// The ordinary pool creates missing state. A managed pilot must never
	// enter this opener, even via the generic draft-rule installer.
	if err := CheckOrdinaryStorePath(path); err != nil {
		return "", err
	}
	query := uri.Query()
	query.Set("_txlock", "immediate")
	query.Add("_pragma", "busy_timeout(10000)")
	uri.RawQuery = query.Encode()
	return uri.String(), nil
}
