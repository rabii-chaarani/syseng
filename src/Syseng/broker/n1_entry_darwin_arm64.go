//go:build syseng_codebasegraph && cgo

package broker

import (
	"net"
	"os"
	"syscall"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

var n1BridgeRole = n1Role{uid: 501, gid: 20, path: n1InstallRoot + "/bridge"}
var n1HostRole = n1Role{uid: 501, gid: 20, path: n1InstallRoot + "/host"}

func n1InstalledRole(name string) (n1Role, bool) {
	role, ok := map[string]n1Role{
		"installer": {uid: 0, gid: 0, path: n1InstallRoot + "/installer"}, "bootstrap": {uid: 0, gid: 0, path: n1InstallRoot + "/bootstrap"},
		"controller": n1ControllerRole, "broker": n1BrokerRole, "engineer": n1EngineerRole,
		"host": n1HostRole, "bridge": n1BridgeRole, "adapter": {uid: 501, gid: 20, path: n1InstallRoot + "/adapter"},
	}[name]
	return role, ok
}

// N1JobSender checks the current Darwin writer, which can differ from the
// process that opened the socket before descriptor transfer.
func N1JobSender(c *net.UnixConn, name string) (first.PilotProcess, error) {
	role, ok := n1InstalledRole(name)
	if !ok || c == nil || os.Geteuid() != 0 || os.Getegid() != 0 {
		return first.PilotProcess{}, errN1Link
	}
	token, e := darwinUnixPeerToken(c)
	if e != nil {
		return first.PilotProcess{}, e
	}
	pin, e := n1PinEndpoint(token, role)
	return pin.process, e
}

func CheckN1Entry(name string) error {
	role, ok := n1InstalledRole(name)
	if !ok || n1CheckInstall() != nil || os.Geteuid() != role.uid || os.Getegid() != role.gid {
		return errN1Link
	}
	token, err := n1SelfAuditToken()
	if err != nil {
		return err
	}
	_, err = n1PinEndpoint(token, role)
	return err
}

// PinN1Relay accepts only the enrolled host and the installed stdio bridge.
// It grants no access to a broker operation or to private review.
func PinN1Relay(c *net.UnixConn, l pr.N1Launch, host bool) (func() bool, error) {
	if c == nil {
		return nil, errN1Link
	}
	if _, err := l.InstalledRoot(); err != nil {
		return nil, err
	}
	role := n1HostRole
	if host {
		role = n1BridgeRole
	}
	token, err := darwinUnixPeerToken(c)
	if err != nil {
		return nil, err
	}
	peer, err := n1PinEndpoint(token, role)
	if err != nil || (!host && peer.process != l.Host) || (host && (l.Host.PID != os.Getpid() || peer.process.PID == l.Adapter.PID)) {
		return nil, first.ErrUnverified
	}
	if host && !l.RegisteredBridge(peer.process.CodeHash) {
		return nil, first.ErrUnverified
	}
	return func() bool {
		other, e := darwinUnixPeerToken(c)
		return e == nil && n1EndpointStillPinned(other, peer)
	}, nil
}

func CheckN1HostPeer(conn *net.UnixConn) error {
	token, err := darwinUnixPeerToken(conn)
	if err != nil {
		return err
	}
	_, err = n1PinEndpoint(token, n1HostRole)
	return err
}

func CheckN1DesktopDirectory() error {
	const dir = n1InstallRoot + "/desktop"
	info, err := os.Lstat(dir)
	if err != nil || info.Mode() != os.ModeDir|0700 || !n1NoGrantACL(dir) {
		return errN1Link
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != 501 || st.Gid != 20 {
		return errN1Link
	}
	return nil
}
