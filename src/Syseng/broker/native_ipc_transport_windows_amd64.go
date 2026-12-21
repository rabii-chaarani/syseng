package broker

import (
	"context"
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

func listenWindowsPipe(ctx context.Context, name string, client windows.Handle, ready chan<- struct{}) (*os.File, error) {
	path, err := localPipeName(name)
	if err != nil {
		return nil, err
	}
	security, err := clientPipeSecurity(client)
	if err != nil {
		return nil, err
	}
	flags := uint32(windows.PIPE_ACCESS_DUPLEX | windows.FILE_FLAG_OVERLAPPED | windows.FILE_FLAG_FIRST_PIPE_INSTANCE)
	pipe, err := windows.CreateNamedPipe(path, flags, windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 0, 0, 0, security)
	if err != nil {
		return nil, err
	}
	if ready != nil {
		close(ready)
	}
	if err := connectWindowsPipe(ctx, pipe); err != nil {
		windows.CloseHandle(pipe)
		return nil, err
	}
	var pid uint32
	if err := windows.GetNamedPipeClientProcessId(pipe, &pid); err != nil {
		windows.CloseHandle(pipe)
		return nil, err
	}
	return authenticatedPipeFile(pipe, name, client, pid)
}

func connectWindowsPipe(ctx context.Context, pipe windows.Handle) error {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	op := windows.Overlapped{HEvent: event}
	switch err := windows.ConnectNamedPipe(pipe, &op); err {
	case nil, windows.ERROR_PIPE_CONNECTED:
		return ctx.Err()
	case windows.ERROR_IO_PENDING:
		drained := make(chan struct{})
		stop := context.AfterFunc(ctx, func() { _ = windows.CancelIoEx(pipe, &op); close(drained) })
		var n uint32
		err = windows.GetOverlappedResult(pipe, &op, &n, true)
		if !stop() {
			<-drained
		}
		return errors.Join(ctx.Err(), err)
	default:
		return err
	}
}

func dialWindowsPipe(name string, server windows.Handle) (*os.File, error) {
	path, err := localPipeName(name)
	if err != nil {
		return nil, err
	}
	flags := uint32(windows.FILE_FLAG_OVERLAPPED | windows.SECURITY_SQOS_PRESENT | windows.SECURITY_IDENTIFICATION)
	pipe, err := windows.CreateFile(path, pipeClientAccess, 0, nil, windows.OPEN_EXISTING, flags, 0)
	if err != nil {
		return nil, err
	}
	var pid uint32
	if err := windows.GetNamedPipeServerProcessId(pipe, &pid); err != nil {
		windows.CloseHandle(pipe)
		return nil, err
	}
	return authenticatedPipeFile(pipe, name, server, pid)
}

func authenticatedPipeFile(pipe windows.Handle, name string, process windows.Handle, pid uint32) (*os.File, error) {
	if err := verifyPipePeer(process, pid); err != nil {
		windows.CloseHandle(pipe)
		return nil, err
	}
	return os.NewFile(uintptr(pipe), name), nil
}
