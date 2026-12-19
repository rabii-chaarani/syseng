package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func verifyServiceImage() bool {
	const pin = nativeBroker + ".sha256"
	if !protectedObject(nativeBroker, 461, 0550) || !protectedObject(pin, 461, 0440) {
		return false
	}
	expected, err := os.ReadFile(pin)
	if err != nil {
		return false
	}
	file, err := os.Open(nativeBroker)
	if err != nil {
		return false
	}
	defer file.Close()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return err == nil && string(expected) == hex.EncodeToString(hash.Sum(nil))+"\n"
}
