package gateway

import (
	"context"
	"errors"
	"io/fs"
	"os"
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

// StartExamination records intent for the enrolled agent. Only the agent can initiate the evidence read.
func (g *OperationGateway) StartExamination(ctx context.Context, a WorkspaceExamination, who api.AuthenticatedCaller, q api.StartExamination) (api.WorkspaceStatus, error) {
	if !a.allows(q.Scope) || q.Repository.SnapshotKey != a.SnapshotID {
		return api.WorkspaceStatus{}, errors.New("select an enrolled scope and revision")
	}
	return g.workspaceExamination(ctx, a, who, "", &q)
}

// ReadExamination resumes an intake under the current enrollment, which may have narrowed since intake.
func (g *OperationGateway) ReadExamination(ctx context.Context, a WorkspaceExamination, who api.AuthenticatedCaller, id string) (api.WorkspaceStatus, error) {
	return g.workspaceExamination(ctx, a, who, id, nil)
}

func (g *OperationGateway) workspaceExamination(ctx context.Context, a WorkspaceExamination, who api.AuthenticatedCaller, id string, q *api.StartExamination) (api.WorkspaceStatus, error) {
	unavailable := errors.New("workspace examination unavailable")
	if g == nil || !a.authorized(ctx, who) {
		return api.WorkspaceStatus{}, unavailable
	}
	// Enrollment can change while the record transaction waits on the agent.
	status, err := a.Records.WorkspaceExamination(ctx, who, a.Author, a.SnapshotID, id, q)
	if err != nil || !a.authorized(ctx, who) || status.ExaminationIntake == nil || !a.allows(status.ExaminationIntake.Scope) {
		return api.WorkspaceStatus{}, unavailable
	}
	return status, nil
}

func (a WorkspaceExamination) authorized(ctx context.Context, who api.AuthenticatedCaller) bool {
	return ctx != nil && ctx.Err() == nil && os.Getenv("SYSENG_ENABLE_WORKSPACE") == "1" &&
		a.Records != nil && who.Role == api.CallerRoleEngineer && who.ProjectId == a.Author.ProjectId &&
		a.Enrolled != nil && a.Enrolled(ctx, who)
}

// Repository paths use slash separators. Reject drive prefixes and alternate separators on every host.
func (a WorkspaceExamination) allows(scope string) bool {
	return fs.ValidPath(scope) && !strings.ContainsAny(scope, "\\:") &&
		(a.Scope == "" || a.Scope == "." || scope == a.Scope || strings.HasPrefix(scope, a.Scope+"/"))
}
