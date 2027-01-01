package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// WorkspaceReader is bound once by the trusted launcher to a single design.
type WorkspaceReader struct {
	Author            api.AuthenticatedCaller
	Profile, DesignID string
	Qualification     []byte
	Enrolled          func(context.Context, api.AuthenticatedCaller) bool
	Records           interface {
		ReadWorkspaceDesign(context.Context, api.AuthenticatedCaller, api.AuthenticatedCaller, string, string) (st.DesignSnapshot, error)
	}
	Resolve func(context.Context, []bc.SourceFile) ([]json.RawMessage, error)
}

func (w WorkspaceReader) authorized(ctx context.Context, who api.AuthenticatedCaller) bool {
	return ctx.Err() == nil && who.Role == api.CallerRoleEngineer && strings.TrimSpace(who.PrincipalId) != "" &&
		who.ProjectId != "" && who.ProjectId == w.Author.ProjectId && w.Author.Role == api.CallerRoleAgent && w.Enrolled != nil && w.Enrolled(ctx, who)
}

func (w WorkspaceReader) Read(ctx context.Context, who api.AuthenticatedCaller, q api.ReadWorkspace) (api.WorkspaceStatus, error) {
	var none api.WorkspaceStatus
	if q.DesignId == "" || q.DesignId != w.DesignID || w.Records == nil || w.Resolve == nil || !w.authorized(ctx, who) {
		return none, errStandalone
	}
	load := func() (st.DesignSnapshot, error) {
		return w.Records.ReadWorkspaceDesign(ctx, who, w.Author, w.Profile, w.DesignID)
	}
	snapshot, err := load()
	rows := snapshot.History
	if err != nil || len(rows) == 0 {
		return none, errStandalone
	}
	files, err := workspaceFiles(w.DesignID, rows)
	if err != nil {
		return none, err
	}
	result := w.projectStatus(snapshot, who)
	elements, err := w.Resolve(ctx, files)
	attachProjection(&result, elements, err)
	if !w.authorized(ctx, who) {
		return none, errStandalone
	}
	latest, err := load()
	if err != nil || !reflect.DeepEqual(snapshot, latest) || !w.authorized(ctx, who) {
		return none, errStandalone
	}
	return result, nil
}

func workspaceFiles(design string, rows []st.Revision) ([]bc.SourceFile, error) {
	var files []bc.SourceFile
	var inputs []string
	for i, r := range rows {
		if r.Status != "approved" && i != len(rows)-1 {
			continue
		}
		if !slices.Equal(inputs, r.Inputs) || r.Fingerprint != designDigest([]any{design, r.Stage, inputs, r.Files}) {
			return nil, errStandalone
		}
		files = append(files, r.Files...)
		inputs = append(inputs, r.ID)
	}
	return files, nil
}
