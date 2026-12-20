// Preserve the model tree relative to the checkout root. The revision hash
// uses that portable name, a zero separator, and a digest of the exact bytes
// written to the copy. It deliberately excludes the temporary directory.
// A model moved or renamed within the tree has a different revision even
// if its contents are identical. Feeding the compiler the ordered copied
// paths binds the calculation and any retained raw evidence to the same input.
// The caller removes the disposable tree if a read, directory creation,
// or file write fails, including errors after some inputs were copied.
// Read each source once and use that byte slice for both writing and hashing.
// A second read could observe a different working revision and produce a
// fingerprint for bytes that were never passed to the native compiler.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

func copyModel(root, directory string, sources []string) ([]string, string, error) {
	hash := sha256.New()
	files := make([]string, 0, len(sources))
	for _, source := range sources {
		relative, _ := filepath.Rel(root, source)
		name := filepath.ToSlash(relative)
		target := filepath.Join(directory, filepath.FromSlash(name))
		fileHash, err := copyModelFile(source, target)
		if err != nil {
			return nil, "", err
		}
		hash.Write([]byte(name))
		hash.Write([]byte{0})
		hash.Write(fileHash[:])
		files = append(files, target)
	}
	return files, hex.EncodeToString(hash.Sum(nil)), nil
}

func copyModelFile(source, target string) ([sha256.Size]byte, error) {
	data, err := os.ReadFile(source)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(data), os.WriteFile(target, data, 0600)
}
