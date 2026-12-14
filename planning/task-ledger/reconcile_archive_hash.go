package main

import (
	"crypto/sha256"
	"fmt"
)

func compareArchive(files map[string][32]byte, model string) error {
	sum := sha256.New()
	for _, path := range sortedIDs(files) {
		sum.Write([]byte(path + "\x00"))
		digest := files[path]
		sum.Write(digest[:])
	}
	if fmt.Sprintf("%x", sum.Sum(nil)) != model {
		return fmt.Errorf("candidate model files differ from approved revision")
	}
	return nil
}
