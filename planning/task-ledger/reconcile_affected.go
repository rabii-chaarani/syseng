package main

import (
	"strings"
)

func affectedCase(id string, cases []string, changed map[string]bool) bool {
	for uc := range changed {
		if strings.Contains(id, uc) {
			return true
		}
		for _, c := range cases {
			if strings.HasPrefix(c, "VC-"+uc+"-") {
				return true
			}
		}
	}
	return false
}
