package workspace

import (
	"context"
	"io"
	"net/http"
	"time"
)

func emptyRequest(r *http.Request) bool {
	b, err := io.ReadAll(io.LimitReader(r.Body, 3))
	return err == nil && string(b) == "{}"
}

func (p *pairing) exchange(w http.ResponseWriter, r *http.Request) {
	var session string
	if emptyRequest(r) {
		session = p.redeem(r)
	}
	if session == "" {
		failure(w, 403, "This launch link is invalid or expired. Open a new workspace.")
		return
	}
	respond(w, 200, map[string]string{"session": session})
}

func (p *pairing) settings(project Project) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !emptyRequest(r) || !p.valid(r) {
			failure(w, 403, "The project session is unavailable. Open a new workspace.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		settings, err := project.ReadSettings(ctx)
		if err != nil {
			p.revoke()
			failure(w, 503, "The broker could not verify this session. Open a new workspace.")
			return
		}
		if !p.valid(r) {
			failure(w, 403, "The session expired. Open a new workspace.")
			return
		}
		info := map[string]any{"settings": settings, "canEdit": project.ReplaceSettings != nil, "canTrace": project.Trace != nil && traceEnabled()}
		if project.ReadDesign != nil && project.DesignID != "" {
			info["designId"] = project.DesignID
		}
		if project.Examine != nil && project.SnapshotID != "" {
			info["snapshotId"] = project.SnapshotID
			info["scope"] = project.Scope
		}
		respond(w, 200, info)
	}
}
