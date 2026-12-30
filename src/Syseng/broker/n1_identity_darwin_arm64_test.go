//go:build syseng_codebasegraph && darwin && arm64 && cgo

package broker

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func TestPinN1PeerRejectsUninstalledProcess(t *testing.T) {
	dir, err := os.MkdirTemp(os.TempDir(), "n1-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "peer.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	client, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := listener.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	if _, err := pinN1Peer(server, true); err == nil {
		t.Fatal("accepted a process outside the pinned controller installation")
	}
}

func TestN1EngineerRequiresARealGraphicalLocalSession(t *testing.T) {
	token := darwinAuditToken{501, 501, 20, 501, 20, 2, ^uint32(1), 1}
	if n1GraphicalLocalEngineer(token) {
		t.Fatal("accepted a non-existent engineer audit session")
	}
}

func TestN1AuditTokenBindsRunningCodeAndGeneration(t *testing.T) {
	process, err := first.PilotProcessIdentity(os.Getpid(), os.Geteuid(), os.Getegid())
	if err != nil {
		t.Fatalf("read current process identity: %v", err)
	}
	token, err := n1SelfAuditToken()
	if err != nil || !n1AuditTokenImageMatches(token, process.CodeHash) {
		t.Fatalf("current audit token did not bind its running image: %v", err)
	}
	token[7]++
	if n1AuditTokenImageMatches(token, process.CodeHash) {
		t.Fatal("accepted a changed process generation")
	}
}
