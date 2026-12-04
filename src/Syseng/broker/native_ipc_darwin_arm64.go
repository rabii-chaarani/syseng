//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	engineeradmission "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type unixHandler func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error)

type UnixHandlers struct {
	AgentDispatch    unixHandler
	HostObservation  unixHandler
	EngineerWorkflow unixHandler
	EngineerReview   unixHandler
}

type unixRequest struct {
	Channel string          `json:"channel"`
	Payload json.RawMessage `json:"payload"`
}

type unixReply struct {
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// NewEngineerUC06WorkflowHandler opts this protected channel into the fixed catalogued UC06 request.
func NewEngineerUC06WorkflowHandler(admit func(context.Context, json.RawMessage) (contracts.InvestigationReply, error)) func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
	return func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		if admit == nil {
			return nil, errors.New("UC06 admission handler is nil")
		}
		requestCtx, endRequest, err := engineeradmission.BindInvestigation(ctx, caller, payload)
		if err != nil {
			return nil, err
		}
		defer endRequest()
		reply, err := admit(requestCtx, payload)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(reply)
		if err != nil {
			return nil, fmt.Errorf("encode UC06 investigation reply: %w", err)
		}
		return encoded, nil
	}
}

// ServeUnix serves one request per connection. Resolve supplies trusted identity
// independently of the request and owns any deployment-specific authentication.
func ServeUnix(ctx context.Context, socketPath string, resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error), handlers UnixHandlers) error {
	if ctx == nil || resolve == nil || !filepath.IsAbs(socketPath) {
		return errors.New("Unix ingress requires a context, trusted resolver, and absolute socket path")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(socketPath))
	if err != nil {
		return fmt.Errorf("resolve Unix socket directory: %w", err)
	}
	directory, err := os.Stat(parent)
	if err != nil {
		return fmt.Errorf("inspect Unix socket directory: %w", err)
	}
	owner, ok := directory.Sys().(*syscall.Stat_t)
	if !directory.IsDir() || directory.Mode().Perm()&0o077 != 0 || !ok || owner.Uid != uint32(os.Geteuid()) {
		return errors.New("Unix socket directory must be private and owned by the broker user")
	}
	path := filepath.Join(parent, filepath.Base(socketPath))
	staging, err := os.MkdirTemp(parent, ".ipc-")
	if err != nil {
		return fmt.Errorf("create Unix socket staging directory: %w", err)
	}
	defer os.Remove(staging)
	bound := filepath.Join(staging, "s")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: bound, Net: "unix"})
	if err != nil {
		return fmt.Errorf("listen on Unix socket: %w", err)
	}
	listener.SetUnlinkOnClose(false)
	defer listener.Close()
	owned, err := os.Lstat(bound)
	if err != nil || owned.Mode()&os.ModeSocket == 0 {
		return errors.New("could not establish the bound Unix socket identity")
	}
	defer removeOwnedUnixSocket(bound, owned)
	if err := os.Chmod(bound, 0o600); err != nil {
		return fmt.Errorf("protect Unix socket: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Publish only the listening, protected socket and preserve any existing entry.
	if err := os.Link(bound, path); err != nil {
		return fmt.Errorf("publish Unix socket: %w", err)
	}
	defer removeOwnedUnixSocket(path, owned)
	if err := os.Remove(bound); err != nil {
		return fmt.Errorf("remove staged Unix socket name: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("accept Unix connection: %w", err)
		}
		serveUnixConnection(ctx, conn, resolve, handlers)
	}
}

func removeOwnedUnixSocket(path string, owned os.FileInfo) {
	if current, err := os.Lstat(path); err == nil && os.SameFile(owned, current) {
		_ = os.Remove(path)
	}
}

func serveUnixConnection(ctx context.Context, conn *net.UnixConn, resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error), handlers UnixHandlers) {
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	dec := json.NewDecoder(conn)
	dec.DisallowUnknownFields()
	var request unixRequest
	if err := dec.Decode(&request); err != nil || len(request.Payload) == 0 {
		_ = json.NewEncoder(conn).Encode(unixReply{Error: "invalid Unix request"})
		return
	}
	caller, err := resolve(ctx, conn)
	if err != nil || caller.PrincipalId == "" || caller.ProjectId == "" {
		_ = json.NewEncoder(conn).Encode(unixReply{Error: "peer identity unavailable"})
		return
	}
	handler, requiredRole := handlers.forChannel(request.Channel)
	if handler == nil || caller.Role != requiredRole {
		_ = json.NewEncoder(conn).Encode(unixReply{Error: "channel is unavailable to this peer"})
		return
	}
	if ctx.Err() != nil {
		return
	}
	if request.Channel == "engineer.workflow" {
		verified, retire := engineeradmission.WithVerifiedIngress(ctx, caller, request.Payload)
		defer retire()
		requestCtx, stop, err := superviseEngineerWorkflowConnection(verified, conn)
		if err != nil {
			_ = json.NewEncoder(conn).Encode(unixReply{Error: "channel did not return a valid reply"})
			return
		}
		defer stop()
		ctx = requestCtx
	}
	payload, err := handler(ctx, caller, request.Payload)
	if err != nil || !json.Valid(payload) {
		_ = json.NewEncoder(conn).Encode(unixReply{Error: "channel did not return a valid reply"})
		return
	}
	_ = json.NewEncoder(conn).Encode(unixReply{Payload: payload})
}

func superviseEngineerWorkflowConnection(parent context.Context, conn *net.UnixConn) (context.Context, func(), error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return nil, nil, fmt.Errorf("open Unix workflow connection control: %w", err)
	}
	kqueue, err := syscall.Kqueue()
	if err != nil {
		return nil, nil, fmt.Errorf("create Unix workflow disconnect watcher: %w", err)
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		_ = syscall.Close(kqueue)
		return nil, nil, fmt.Errorf("create Unix workflow watcher wake pipe: %w", err)
	}
	requestCtx, cancel := context.WithCancel(parent)
	var connectionFD uint64
	var registerErr error
	// The read filter reports CloseWrite as EOF even though a reply can still be delivered.
	controlErr := raw.Control(func(fd uintptr) {
		connectionFD = uint64(fd)
		_, registerErr = syscall.Kevent(kqueue, []syscall.Kevent_t{
			{Ident: connectionFD, Filter: syscall.EVFILT_WRITE, Flags: syscall.EV_ADD | syscall.EV_CLEAR},
			{Ident: uint64(reader.Fd()), Filter: syscall.EVFILT_READ, Flags: syscall.EV_ADD | syscall.EV_CLEAR},
		}, nil, nil)
	})
	if controlErr != nil || registerErr != nil {
		cancel()
		_ = reader.Close()
		_ = writer.Close()
		_ = syscall.Close(kqueue)
		if controlErr != nil {
			return nil, nil, fmt.Errorf("register Unix workflow connection watcher: %w", controlErr)
		}
		return nil, nil, fmt.Errorf("register Unix workflow connection watcher: %w", registerErr)
	}
	var closeWriter sync.Once
	wake := func() { closeWriter.Do(func() { _ = writer.Close() }) }
	stopWake := context.AfterFunc(requestCtx, wake)
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		events := make([]syscall.Kevent_t, 2)
		for {
			count, err := syscall.Kevent(kqueue, nil, events, nil)
			if errors.Is(err, syscall.EINTR) {
				continue
			}
			if err != nil {
				cancel()
				return
			}
			if requestCtx.Err() != nil {
				return
			}
			for _, event := range events[:count] {
				switch {
				case event.Ident == connectionFD && event.Filter == syscall.EVFILT_WRITE:
					if event.Flags&(syscall.EV_EOF|syscall.EV_ERROR) != 0 {
						cancel()
						return
					}
				case event.Ident == uint64(reader.Fd()) && event.Filter == syscall.EVFILT_READ:
					if requestCtx.Err() != nil {
						return
					}
					if event.Flags&syscall.EV_ERROR != 0 {
						cancel()
						return
					}
				}
			}
		}
	}()
	stop := func() {
		stopWake()
		cancel()
		wake()
		<-watcherDone
		_ = reader.Close()
		_ = syscall.Close(kqueue)
	}
	return requestCtx, stop, nil
}

func (handlers UnixHandlers) forChannel(channel string) (unixHandler, contracts.CallerRole) {
	switch channel {
	case "agent.dispatch":
		return handlers.AgentDispatch, contracts.CallerRoleAgent
	case "host.observation":
		return handlers.HostObservation, contracts.CallerRoleAgent
	case "engineer.workflow":
		return handlers.EngineerWorkflow, contracts.CallerRoleEngineer
	case "engineer.review":
		return handlers.EngineerReview, contracts.CallerRoleEngineer
	default:
		return nil, ""
	}
}
