// Use a SQLite file URI to encode spaces and URI punctuation in checkout
// names. Absolute paths keep database selection independent of the binary
// location. A Windows drive path needs a leading slash in its file URI.
//
// Both access modes require an existing ledger. Set the foreign-key check
// and contention timeout on the connection through the driver parameters.
// The immediate lock belongs only to writers, allowing ordinary status
// and ready queries to read consistent snapshots without reserving a write.
package main

import (
	"net/url"
	"path/filepath"
	"strings"
)

func databaseURL(path string, write bool) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	file := filepath.ToSlash(absolute)
	if !strings.HasPrefix(file, "/") {
		file = "/" + file
	}
	uri := url.URL{Scheme: "file", Path: file}
	params := url.Values{"mode": {"ro"}, "_pragma": {"busy_timeout(10000)", "foreign_keys(1)"}}
	if write {
		params.Set("mode", "rw")
		params.Set("_txlock", "immediate")
	}
	uri.RawQuery = params.Encode()
	return uri.String(), nil
}
