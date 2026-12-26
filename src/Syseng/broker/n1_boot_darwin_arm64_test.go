//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"testing"

	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

func TestN1BootNoAmbientStartup(t *testing.T) {
	for _, restart := range []bool{false, true} {
		session := n1BrokerStart{launch: pr.N1Launch{Restart: restart}}
		if m, err := session.open(t.Context()); err == nil || m != nil {
			t.Fatal("ambient startup")
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if m, err := session.open(ctx); err == nil || m != nil {
			t.Fatal("cancelled startup")
		}
	}
}
