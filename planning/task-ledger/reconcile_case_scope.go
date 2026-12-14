package main

import (
	"regexp"
	"strings"
)

var useCasePath = regexp.MustCompile(`(?:^|/)(UC[0-9]{2})(?:[._/]|$)`)

func changedCases(s snapshot) (map[string]bool, bool) {
	changed := map[string]bool{}
	broad := false
	for _, files := range []map[string]string{s.Approved, s.Files} {
		for path := range files {
			if !strings.HasPrefix(path, "model/") || !strings.HasSuffix(path, ".sysml") || s.Approved[path] == s.Files[path] {
				continue
			}
			if match := useCasePath.FindStringSubmatch(path); len(match) == 2 {
				changed[match[1]] = true
			} else {
				broad = true
			}
		}
	}
	return changed, broad
}
