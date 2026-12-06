package main

import (
	"fmt"
	"os"
)

// main prints one concise diagnostic while retaining a failing process status.
func main() {
	if err := execute(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "TDD plan:", err)
		os.Exit(1)
	}
}
