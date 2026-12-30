//go:build syseng_codebasegraph && cgo

package broker

import (
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"testing"
)

func TestN1SocketGrants(t *testing.T) {
	// Exercise actual Darwin ACLs under the intended Mac's console account.
	if os.Geteuid() != 501 {
		t.Skip("requires the enrolled desktop UID")
	}
	u, err := user.LookupId("501")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "n1-acl-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "link")
	socket, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	grant := func(where, rights string) {
		t.Helper()
		if out, err := exec.Command("/bin/chmod", "+a", "user:"+u.Username+" allow "+rights, where).CombinedOutput(); err != nil {
			t.Fatalf("set fixture rights: %s %v", out, err)
		}
	}
	if !n1NoGrantACL(dir) || n1ExactACL(path, false) {
		t.Fatal("wrong default ACL")
	}
	grant(dir, "search")
	grant(path, "write")
	if !n1ExactACL(dir, true) || !n1ExactACL(path, false) || n1NoGrantACL(dir) {
		t.Fatal("expected minimal enrollment grants")
	}
	grant(dir, "list")
	grant(path, "read")
	if n1ExactACL(dir, true) || n1ExactACL(path, false) {
		t.Fatal("accepted unrelated permissions")
	}
}
