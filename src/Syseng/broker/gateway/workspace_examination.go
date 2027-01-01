package gateway

import (
	"context"
	"errors"
	"os"
	"path"
	"strings"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// WorkspaceExamination is pinned by the launcher, never populated from a browser request.
type WorkspaceExamination struct {
	Author     api.AuthenticatedCaller
	SnapshotID string
	Scope      string
	Enrolled   func(context.Context, api.AuthenticatedCaller) bool
	Records    interface {
		WorkspaceExamination(context.Context, api.AuthenticatedCaller, api.AuthenticatedCaller, string, string, *api.StartExamination) (api.WorkspaceStatus, error)
	}
}

func (g *OperationGateway) StartExamination(ctx context.Context, a WorkspaceExamination, who api.AuthenticatedCaller, q api.StartExamination) (api.WorkspaceStatus, error) {
	if !a.allows(q.Scope) || q.Repository.SnapshotKey != a.SnapshotID {
		return api.WorkspaceStatus{}, errors.New("select an enrolled scope and revision")
	}
	return g.workspaceExamination(ctx, a, who, "", &q)
}

func (g *OperationGateway) ReadExamination(ctx context.Context, a WorkspaceExamination, who api.AuthenticatedCaller, id string) (api.WorkspaceStatus, error) {
	return g.workspaceExamination(ctx, a, who, id, nil)
}

func (g *OperationGateway) workspaceExamination(ctx context.Context, a WorkspaceExamination, who api.AuthenticatedCaller, id string, q *api.StartExamination) (api.WorkspaceStatus, error) {
	authorized := func() bool {
		return g != nil && ctx != nil && ctx.Err() == nil && os.Getenv("SYSENG_ENABLE_WORKSPACE") == "1" && a.Records != nil && who.Role == api.CallerRoleEngineer && who.ProjectId == a.Author.ProjectId && a.Enrolled != nil && a.Enrolled(ctx, who)
	}
	unavailable := errors.New("workspace examination unavailable")
	if !authorized() {
		return api.WorkspaceStatus{}, unavailable
	}
	status, err := a.Records.WorkspaceExamination(ctx, who, a.Author, a.SnapshotID, id, q)
	if err != nil || !authorized() || status.ExaminationIntake == nil || !a.allows(status.ExaminationIntake.Scope) {
		return api.WorkspaceStatus{}, unavailable
	}
	return status, nil
}

func (a WorkspaceExamination) allows(scope string) bool {
	if scope == "" || path.IsAbs(scope) || path.Clean(scope) != scope || scope == ".." || strings.HasPrefix(scope, "../") || strings.ContainsAny(scope, "\\:") {
		return false
	}
	return a.Scope == "" || a.Scope == "." || scope == a.Scope || strings.HasPrefix(scope, a.Scope+"/")
}
