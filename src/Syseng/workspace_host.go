//go:build workspace

package syseng

import (
	"context"
	"errors"
	"time"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/workspace"
)

// ServeWorkspace binds a tab to the engineer and project established by the
// protected transport. Each read rechecks enrollment through the same gateway.
func ServeWorkspace(ctx context.Context, g *gateway.OperationGateway, owner dc.WorkspaceReviews,
	engineer api.AuthenticatedCaller, trace workspace.TraceLookup, ready chan<- string) error {
	return ServeProjectWorkspace(ctx, g, owner, engineer, trace, nil, ready)
}

func ServeProjectWorkspace(ctx context.Context, g *gateway.OperationGateway, owner dc.WorkspaceReviews, engineer api.AuthenticatedCaller, trace workspace.TraceLookup, examination *gateway.WorkspaceExamination, ready chan<- string) error {
	read := func(c context.Context) (api.ApprovalSettings, error) {
		return g.WorkspaceReview(c, owner, engineer, api.ReadApprovalPoints{})
	}
	initial, cancel := context.WithTimeout(ctx, 10*time.Second)
	_, err := read(initial)
	cancel()
	if err != nil {
		return err
	}
	project := workspace.Project{ReadSettings: read, Trace: trace}
	if examination != nil {
		access := *examination
		access.Enrolled = owner.Enrolled
		project.SnapshotID = access.SnapshotID
		project.Scope = access.Scope
		project.Examine = func(c context.Context, q api.EngineerCall) (api.WorkspaceStatus, error) {
			switch cmd := q.(type) {
			case api.StartExamination:
				return g.StartExamination(c, access, engineer, cmd)
			case api.ReadExamination:
				return g.ReadExamination(c, access, engineer, cmd.IntakeId)
			default:
				return api.WorkspaceStatus{}, errors.New("unsupported examination request")
			}
		}
	}
	if owner.Design != nil {
		reader := *owner.Design
		reader.Enrolled = owner.Enrolled
		project.DesignID = reader.DesignID
		project.ReadDesign = func(c context.Context, q api.ReadWorkspace) (api.WorkspaceStatus, error) {
			return g.ReadWorkspace(c, reader, engineer, q)
		}
	}
	if owner.Confirm != nil {
		project.ReplaceSettings = func(c context.Context, cmd api.ReplaceApprovalPoints) (api.ApprovalSettings, error) {
			return g.WorkspaceReview(c, owner, engineer, cmd)
		}
	}
	return workspace.Serve(ctx, project, ready)
}
