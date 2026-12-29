// Command ownercheck verifies handwritten operation and callback evidence.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/rabii-chaarani/syseng/tests/model/internal/owner"
	"os"
	"path/filepath"
)

func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: ownercheck GO SYSML")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	r := owner.Runner{Root: root, Go: os.Args[1], SysML: os.Args[2]}
	var input owner.Input
	decoder := json.NewDecoder(os.Stdin)
	decoder.UseNumber()
	if err := decoder.Decode(&input); err != nil {
		return err
	}
	result, err := r.Audit(context.Background(), input)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
