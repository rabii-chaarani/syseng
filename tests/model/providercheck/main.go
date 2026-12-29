// Command providercheck verifies one eligible owner for the traceability audit.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/rabii-chaarani/syseng/tests/model/internal/provider"
)

func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: providercheck UC02|UC08 GO")
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	var rows []provider.Binding
	if err := json.Unmarshal(input, &rows); err != nil {
		return err
	}
	sites, err := provider.Verify(context.Background(), ".", os.Args[2], os.Args[1], rows)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(sites)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
