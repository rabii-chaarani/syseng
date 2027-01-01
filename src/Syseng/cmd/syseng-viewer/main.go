//go:build workspace

// Command syseng-viewer opens local SysML files without enrolling an engineer.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/workspace"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ready := make(chan string)
	go func() {
		select {
		case link := <-ready:
			fmt.Println("Open this private link once within two minutes. Press Ctrl+C to stop the viewer.")
			fmt.Println(link)
		case <-ctx.Done():
		}
	}()
	if err := workspace.Serve(ctx, workspace.Project{ReadSettings: preview}, ready); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// An empty revision allows preset previews but never authorises a project write.
func preview(context.Context) (api.ApprovalSettings, error) {
	return api.ApprovalSettings{AvailablePoints: dc.WorkspacePoints(), Selection: api.ApprovalSelection{Preset: api.ReviewPresetHuman, Points: []string{}}}, nil
}
