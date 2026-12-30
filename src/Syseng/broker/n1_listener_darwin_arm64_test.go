//go:build syseng_codebasegraph && cgo

package broker

import "testing"

func TestN1RefuseUninstalledListener(t *testing.T) {
	for _, review := range []bool{false, true} {
		if l, err := ListenN1(review); err == nil || l != nil {
			t.Fatal("ambient listener allowed")
		}
	}
}
