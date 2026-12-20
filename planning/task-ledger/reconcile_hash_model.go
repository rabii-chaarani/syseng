package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

func (s *snapshot) modelHash() error {
	digest := sha256.New()
	for _, name := range sortedIDs(s.Files) {
		if strings.HasPrefix(name, "model/") && strings.HasSuffix(name, ".sysml") {
			sum, err := hex.DecodeString(s.Files[name])
			if err != nil {
				return err
			}
			digest.Write([]byte(name + "\x00"))
			digest.Write(sum)
		}
	}
	s.Model = fmt.Sprintf("%x", digest.Sum(nil))
	return nil
}
