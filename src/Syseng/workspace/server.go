//go:build workspace

package workspace

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"time"
)

//go:embed dist
var client embed.FS

// Serve gives the trusted launcher a one-use URL. Cancelling the project
// context closes the listener, including connections waiting for the broker.
func Serve(ctx context.Context, project Project, ready chan<- string) error {
	if !enabled() || project.ReadSettings == nil || ready == nil {
		return errors.New("enable the workspace from an authenticated project")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	assets, err := fs.Sub(client, "dist")
	if err != nil {
		return err
	}
	handler, link, err := Open("http://"+listener.Addr().String(), assets, project)
	if err != nil {
		return err
	}
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, IdleTimeout: time.Minute,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	return serveUntilCancelled(ctx, server, listener, link, ready)
}

func serveUntilCancelled(ctx context.Context, server *http.Server, listener net.Listener, link string, ready chan<- string) error {
	finished := make(chan error, 1)
	go func() { finished <- server.Serve(listener) }()
	select {
	case ready <- link:
	case err := <-finished:
		return err
	case <-ctx.Done():
	}
	stop := context.AfterFunc(ctx, func() { _ = server.Close() })
	defer stop()
	err := <-finished
	if errors.Is(err, http.ErrServerClosed) && ctx.Err() != nil {
		return nil
	}
	return err
}
