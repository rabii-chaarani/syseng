//go:build syseng_codebasegraph && cgo

package broker

import (
	"net"
	"testing"
)

func TestN1ReviewLifetime(t *testing.T) {
	a := darwinAuditToken{501, 501, 20, 501, 20, 100, 24, 5}
	if n1EngineerBinding(a) == [32]byte{} {
		t.Fatal("missing pin")
	}
	for i := range a {
		b := a
		b[i]++
		if n1EngineerBinding(a) == n1EngineerBinding(b) {
			t.Fatal("other audit session or generation", i)
		}
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: t.TempDir() + "/s"})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	b := n1BrokerStart{}
	if err = b.runWithReview(t.Context(), listener, nil); err == nil {
		t.Fatal("unregistered review endpoint accepted")
	}
}

func TestNoStandaloneN1Broker(t *testing.T) {
	if err := RunN1Broker(t.Context(), N1BrokerTicket{}, nil, nil, nil); err == nil {
		t.Fatal("unsigned launch")
	}
}
