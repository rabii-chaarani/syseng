package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
)

func checkArchive(data []byte, model string) error {
	reader := tar.NewReader(bytes.NewReader(data))
	files := map[string][32]byte{}
	for {
		h, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if !strings.HasSuffix(h.Name, ".sysml") {
			continue
		}
		if h.Typeflag != tar.TypeReg {
			return fmt.Errorf("unexpected model entry %s", h.Name)
		}
		body, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		files[h.Name] = sha256.Sum256(body)
	}
	return compareArchive(files, model)
}
