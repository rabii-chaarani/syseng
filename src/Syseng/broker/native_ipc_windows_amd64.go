package broker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unsafe"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

type WindowsHandlers = nativeIPCHandlers

// WindowsPeer identifies the live process observed by the pipe server.
type WindowsPeer struct {
	ProcessID    uint32
	CreationTime windows.Filetime
}

// WindowsGrant carries a caller independently registered by trusted startup.
// Context ends on revocation and bounds any admitted request.
type WindowsGrant struct {
	Caller  contracts.AuthenticatedCaller
	Context context.Context
}

// ServeNamedPipe opts into local Windows IPC. Resolve must derive the grant
// only from trusted registration, retaining the provisioned process handle.
func ServeNamedPipe(
	ctx context.Context,
	name string,
	clientSID *windows.SID,
	resolve func(context.Context, WindowsPeer) (WindowsGrant, error),
	handlers WindowsHandlers,
) error {
	short, local := strings.CutPrefix(name, `\\.\pipe\`)
	if ctx == nil || resolve == nil || !local || short == "" || strings.ContainsAny(short, `\/:`) {
		return errors.New("Windows ingress requires a context, trusted resolver, and local pipe name")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	security, err := namedPipeSecurity(clientSID)
	if err != nil {
		return err
	}
	create := func(flags uint32) (windows.Handle, error) {
		return windows.CreateNamedPipe(path, flags|windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_OVERLAPPED,
			windows.PIPE_REJECT_REMOTE_CLIENTS, windows.PIPE_UNLIMITED_INSTANCES, 4096, 4096, 0, security)
	}
	next, err := create(windows.FILE_FLAG_FIRST_PIPE_INSTANCE)
	if err != nil {
		return fmt.Errorf("create protected Windows named pipe: %w", err)
	}
	defer func() {
		if next != windows.InvalidHandle {
			_ = windows.CloseHandle(next)
		}
	}()
	for ctx.Err() == nil {
		conn := next
		acceptErr := acceptNamedPipe(ctx, conn)
		if acceptErr != nil && !errors.Is(acceptErr, windows.ERROR_NO_DATA) {
			return fmt.Errorf("accept Windows pipe connection: %w", acceptErr)
		}
		// Keep at least one owned instance until shutdown.
		next, err = create(0)
		if err != nil {
			_ = windows.CloseHandle(conn)
			return fmt.Errorf("keep protected Windows named pipe: %w", err)
		}
		if ctx.Err() != nil {
			_ = windows.CloseHandle(conn)
			break
		}
		if acceptErr != nil {
			_ = windows.CloseHandle(conn)
			continue
		}
		serveNamedPipeRequest(ctx, name, conn, resolve, handlers)
	}
	return ctx.Err()
}

func namedPipeSecurity(clientSID *windows.SID) (*windows.SecurityAttributes, error) {
	broker, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("identify Windows broker account: %w", err)
	}
	if clientSID == nil || !clientSID.IsValid() || broker.User.Sid.Equals(clientSID) {
		return nil, errors.New("Windows ingress requires a distinct authorized client account")
	}
	clientAccess := uint32(windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.SYNCHRONIZE)
	owner := broker.User.Sid.String()
	sddl := fmt.Sprintf("O:%sD:P(A;;FA;;;%s)(A;;0x%x;;;%s)", owner, owner, clientAccess, clientSID)
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return nil, fmt.Errorf("protect Windows named pipe: %w", err)
	}
	attrs := &windows.SecurityAttributes{SecurityDescriptor: descriptor}
	attrs.Length = uint32(unsafe.Sizeof(*attrs))
	return attrs, nil
}

func acceptNamedPipe(ctx context.Context, pipe windows.Handle) error {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	operation := windows.Overlapped{HEvent: event}
	switch err := windows.ConnectNamedPipe(pipe, &operation); {
	case err == nil || errors.Is(err, windows.ERROR_PIPE_CONNECTED):
		return ctx.Err()
	case !errors.Is(err, windows.ERROR_IO_PENDING):
		return err
	}
	canceled := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = windows.CancelIoEx(pipe, &operation)
		close(canceled)
	})
	var transferred uint32
	err = windows.GetOverlappedResult(pipe, &operation, &transferred, true)
	if !stop() {
		<-canceled
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func serveNamedPipeRequest(
	ctx context.Context,
	name string,
	pipe windows.Handle,
	resolve func(context.Context, WindowsPeer) (WindowsGrant, error),
	handlers WindowsHandlers,
) {
	file := os.NewFile(uintptr(pipe), name)
	defer file.Close()
	stop := context.AfterFunc(ctx, func() { _ = file.Close() })
	defer stop()
	serveNativeRequest(ctx, file, "invalid Windows request",
		func(ctx context.Context) (contracts.AuthenticatedCaller, context.Context, error) {
			raw, err := file.SyscallConn()
			if err != nil {
				return contracts.AuthenticatedCaller{}, nil, err
			}
			var caller contracts.AuthenticatedCaller
			var grant context.Context
			var resolveErr error
			err = raw.Control(func(handle uintptr) {
				caller, grant, resolveErr = resolveNamedPipePeer(ctx, windows.Handle(handle), resolve)
			})
			if err != nil {
				return contracts.AuthenticatedCaller{}, nil, err
			}
			return caller, grant, resolveErr
		},
		func(ctx context.Context, _ string) (context.Context, func(), error) {
			return superviseNamedPipeConnection(ctx, file)
		}, handlers)
}

func resolveNamedPipePeer(
	ctx context.Context,
	pipe windows.Handle,
	resolve func(context.Context, WindowsPeer) (WindowsGrant, error),
) (contracts.AuthenticatedCaller, context.Context, error) {
	var peer WindowsPeer
	if err := windows.GetNamedPipeClientProcessId(pipe, &peer.ProcessID); err != nil {
		return contracts.AuthenticatedCaller{}, nil, err
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, peer.ProcessID)
	if err != nil {
		return contracts.AuthenticatedCaller{}, nil, err
	}
	defer windows.CloseHandle(process)
	var exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(process, &peer.CreationTime, &exit, &kernel, &user); err != nil {
		return contracts.AuthenticatedCaller{}, nil, err
	}
	grant, err := resolve(ctx, peer)
	if err != nil {
		return contracts.AuthenticatedCaller{}, nil, err
	}
	live, err := windows.WaitForSingleObject(process, 0)
	if err != nil || live != uint32(windows.WAIT_TIMEOUT) || grant.Context == nil {
		return contracts.AuthenticatedCaller{}, nil, errors.New("Windows peer or role grant unavailable")
	}
	return grant.Caller, grant.Context, nil
}

func superviseNamedPipeConnection(ctx context.Context, file *os.File) (context.Context, func(), error) {
	if err := file.SetReadDeadline(time.Time{}); err != nil {
		return nil, nil, err
	}
	request, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		// A duplex pipe reports full client close on read. Each connection carries one call.
		var extra [1]byte
		_, _ = file.Read(extra[:])
		cancel()
	}()
	return request, func() {
		cancel()
		_ = file.SetReadDeadline(time.Now())
		<-done
	}, nil
}
