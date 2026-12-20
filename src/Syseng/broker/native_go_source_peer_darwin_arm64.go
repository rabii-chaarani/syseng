//go:build darwin && arm64

package broker

import (
	"context"
	"errors"
	"net"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/unix"
)

func enrolledSourcePeer(role string, pid int, uid uint32, caller contracts.AuthenticatedCaller) unixPeerResolver {
	return func(ctx context.Context, conn *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		actualPID, actualUID, err := nativeSourcePeer(conn)
		if err != nil || ctx.Err() != nil || actualPID != pid || actualUID != uid {
			return contracts.AuthenticatedCaller{}, errors.New("peer is outside the enrolled source role")
		}
		recordNativeSourcePeer(role, actualPID)
		return caller, nil
	}
}

func nativeSourcePeer(conn *net.UnixConn) (int, uint32, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, 0, err
	}
	var cred *unix.Xucred
	var pid int
	var socketError error
	err = raw.Control(func(fd uintptr) {
		cred, socketError = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		if socketError == nil {
			pid, socketError = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
		}
	})
	if err != nil || socketError != nil {
		return 0, 0, errors.Join(err, socketError)
	}
	return pid, cred.Uid, nil
}
