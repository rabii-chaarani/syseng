package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func verifyServiceImage(path string, group uint32) bool {
	pin := path + ".sha256"
	if !protectedObject(path, group, 0550) || !protectedObject(pin, group, 0440) {
		return false
	}
	expected, err := os.ReadFile(pin)
	if err != nil {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return err == nil && string(expected) == hex.EncodeToString(hash.Sum(nil))+"\n"
}
