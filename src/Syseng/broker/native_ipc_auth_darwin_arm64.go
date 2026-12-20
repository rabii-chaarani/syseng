//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/unix"
)

const (
	// CS_OPS_* values are from XNU's sys/codesign.h.
	darwinCSOpsStatus = 0
	darwinCSOpsCDHash = 5
	darwinCSValid     = 1
)

// Darwin audit_token_t has eight 32-bit words; val[5] is the PID and val[7] is its generation.
type darwinAuditToken [8]uint32

// DarwinUnixPeerResolverConfig pins the image allowed to receive broker-side process admission.
// Host and engineer roles are assigned to distinct audit tokens, not to this image hash.
type DarwinUnixPeerResolverConfig struct {
	ProjectID          string
	ProcessImageCDHash string
}

// DarwinUnixPeerResolver associates trusted live macOS process generations with authenticated callers.
type DarwinUnixPeerResolver struct {
	projectID string
	imageHash [20]byte
	mu        sync.RWMutex
	peers     map[darwinAuditToken]contracts.AuthenticatedCaller
}

func NewDarwinUnixPeerResolver(config DarwinUnixPeerResolverConfig) (*DarwinUnixPeerResolver, error) {
	if strings.TrimSpace(config.ProjectID) == "" {
		return nil, errors.New("Darwin Unix peer resolver requires a project ID")
	}
	if strings.TrimSpace(config.ProcessImageCDHash) == "" {
		return nil, errors.New("Darwin Unix peer resolver requires an image CDHash")
	}
	hashBytes, err := hex.DecodeString(config.ProcessImageCDHash)
	if err != nil || len(hashBytes) != 20 {
		return nil, errors.New("Darwin Unix peer resolver requires a 40-character hexadecimal image CDHash")
	}
	var imageHash [20]byte
	copy(imageHash[:], hashBytes)
	return &DarwinUnixPeerResolver{
		projectID: strings.TrimSpace(config.ProjectID),
		imageHash: imageHash,
		peers:     make(map[darwinAuditToken]contracts.AuthenticatedCaller),
	}, nil
}

// Admit binds a role to a specific live process token. Call only from broker-owned
// bootstrap code after it independently identifies the accepted provisioning peer.
func (resolver *DarwinUnixPeerResolver) Admit(ctx context.Context, conn *net.UnixConn, principalID string, role contracts.CallerRole) error {
	if resolver == nil || ctx == nil || conn == nil || strings.TrimSpace(principalID) == "" {
		return errors.New("Darwin Unix peer admission is incomplete")
	}
	if role != contracts.CallerRoleAgent && role != contracts.CallerRoleEngineer {
		return errors.New("Darwin Unix peer role is unsupported")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	token, err := darwinUnixPeerToken(conn)
	if err != nil {
		return fmt.Errorf("read Darwin Unix peer token: %w", err)
	}
	if err := resolver.checkImage(token); err != nil {
		return fmt.Errorf("admit Darwin Unix peer: %w", err)
	}
	caller := contracts.AuthenticatedCaller{PrincipalId: strings.TrimSpace(principalID), ProjectId: resolver.projectID, Role: role}
	resolver.mu.Lock()
	defer resolver.mu.Unlock()
	if existing, ok := resolver.peers[token]; ok && existing != caller {
		return errors.New("Darwin Unix peer token is already provisioned differently")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	resolver.peers[token] = caller
	return nil
}

func (resolver *DarwinUnixPeerResolver) Resolve(ctx context.Context, conn *net.UnixConn) (contracts.AuthenticatedCaller, error) {
	if resolver == nil || ctx == nil || conn == nil {
		return contracts.AuthenticatedCaller{}, errors.New("Darwin Unix peer resolver is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return contracts.AuthenticatedCaller{}, err
	}
	token, err := darwinUnixPeerToken(conn)
	if err != nil {
		return contracts.AuthenticatedCaller{}, fmt.Errorf("read Darwin Unix peer token: %w", err)
	}
	resolver.mu.RLock()
	caller, ok := resolver.peers[token]
	resolver.mu.RUnlock()
	if !ok {
		return contracts.AuthenticatedCaller{}, errors.New("Darwin Unix peer process was not provisioned")
	}
	if err := resolver.checkImage(token); err != nil {
		return contracts.AuthenticatedCaller{}, fmt.Errorf("verify Darwin Unix peer process: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return contracts.AuthenticatedCaller{}, err
	}
	return caller, nil
}

func (resolver *DarwinUnixPeerResolver) checkImage(token darwinAuditToken) error {
	var status uint32
	if err := darwinCSOpsAuditToken(token, darwinCSOpsStatus, unsafe.Pointer(&status), unsafe.Sizeof(status)); err != nil {
		return fmt.Errorf("read process code-signing status: %w", err)
	}
	runtime.KeepAlive(&status)
	if status&darwinCSValid == 0 {
		return errors.New("peer process code signature is not valid")
	}
	var hash [20]byte
	if err := darwinCSOpsAuditToken(token, darwinCSOpsCDHash, unsafe.Pointer(&hash[0]), unsafe.Sizeof(hash)); err != nil {
		return fmt.Errorf("read process code-signing hash: %w", err)
	}
	runtime.KeepAlive(&hash)
	if hash != resolver.imageHash {
		return errors.New("peer process image does not match the provisioned image")
	}
	return nil
}

func darwinUnixPeerToken(conn *net.UnixConn) (darwinAuditToken, error) {
	var token darwinAuditToken
	raw, err := conn.SyscallConn()
	if err != nil {
		return token, err
	}
	var socketErr error
	controlErr := raw.Control(func(fd uintptr) {
		length := uint32(unsafe.Sizeof(token))
		_, _, errno := unix.Syscall6(unix.SYS_GETSOCKOPT, fd, uintptr(unix.SOL_LOCAL), uintptr(unix.LOCAL_PEERTOKEN), uintptr(unsafe.Pointer(&token[0])), uintptr(unsafe.Pointer(&length)), 0)
		if errno != 0 {
			socketErr = errno
			return
		}
		if length != uint32(unsafe.Sizeof(token)) {
			socketErr = fmt.Errorf("unexpected audit token size %d", length)
			return
		}
		if token[5] == 0 {
			socketErr = errors.New("audit token has no peer PID")
		}
	})
	runtime.KeepAlive(conn)
	runtime.KeepAlive(&token)
	if controlErr != nil {
		return token, controlErr
	}
	if socketErr != nil {
		return token, socketErr
	}
	return token, nil
}

func darwinCSOpsAuditToken(token darwinAuditToken, operation int, buffer unsafe.Pointer, size uintptr) error {
	// The kernel validates the token's PID version on each code-signing lookup.
	_, _, errno := unix.Syscall6(unix.SYS_CSOPS_AUDITTOKEN, uintptr(token[5]), uintptr(operation), uintptr(buffer), size, uintptr(unsafe.Pointer(&token[0])), 0)
	runtime.KeepAlive(&token)
	runtime.KeepAlive(buffer)
	if errno != 0 {
		return errno
	}
	return nil
}
