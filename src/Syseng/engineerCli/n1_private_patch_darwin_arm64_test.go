//go:build syseng_codebasegraph && cgo

package engineerCli

import "testing"

func TestN1PrivateDisplayPath(t *testing.T) {
	if n1DisplayDirectory != "private" {
		t.Fatal("patch exposed beside installed public executables")
	}
}
