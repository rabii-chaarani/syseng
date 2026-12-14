package main

import (
	"encoding/hex"
	"strings"
)

func logicalID(id string) string {
	core, red := strings.CutSuffix(id, ".red")
	if i := strings.LastIndex(core, "."); i >= 0 && len(core[i+1:]) == 16 {
		if _, err := hex.DecodeString(core[i+1:]); err == nil {
			core = core[:i]
		}
	}
	if red {
		return core + ".red"
	}
	return core
}
