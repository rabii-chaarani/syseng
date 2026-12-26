package broker

import (
	"context"
	"errors"
	"net"
	"os"
	"unsafe"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/unix"
)

// The ordinary native host launches both children from the same pinned binary.
// Retain the process generation as well as checking each connection's audit token.
func (cfg NativeGoSourceConfig) examinationPeer(pid int, resolve unixPeerResolver) (unixPeerResolver, error) {
	invalid := errors.New("unverified native examination process")
	if cfg.HostPID != os.Getppid() || cfg.UID != uint32(os.Geteuid()) {
		return nil, invalid
	}
	peer, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || peer == nil || int(peer.Proc.P_pid) != pid || peer.Proc.P_starttime.Sec == 0 || pid == cfg.AdapterPID && int(peer.Eproc.Ppid) != cfg.HostPID {
		return nil, invalid
	}
	var verifier DarwinUnixPeerResolver
	hash := &verifier.imageHash
	_, _, errno := unix.Syscall6(unix.SYS_CSOPS, uintptr(os.Getpid()), darwinCSOpsCDHash, uintptr(unsafe.Pointer(&hash[0])), unsafe.Sizeof(*hash), 0, 0)
	if errno != 0 {
		return nil, invalid
	}
	return func(ctx context.Context, c *net.UnixConn) (api.AuthenticatedCaller, error) {
		token, err := darwinUnixPeerToken(c)
		if err != nil || int(token[5]) != pid || verifier.checkImage(token) != nil {
			return api.AuthenticatedCaller{}, invalid
		}
		live, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
		if err != nil || live == nil || live.Proc.P_starttime != peer.Proc.P_starttime || cfg.HostPID != os.Getppid() {
			return api.AuthenticatedCaller{}, invalid
		}
		return resolve(ctx, c)
	}, nil
}
