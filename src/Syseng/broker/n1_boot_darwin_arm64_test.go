//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"testing"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func TestN1BootNoAmbientStartup(t *testing.T) {
	for _, renewal := range []*first.Renewal{nil, {}} {
		session := n1BrokerStart{renewal: renewal}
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
