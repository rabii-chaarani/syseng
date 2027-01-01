package workspace

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func traceEnabled() bool {
	return enabled() && os.Getenv("SYSENG_ENABLE_TRACE") == "1" && os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") == "1"
}

func parseTrace(w http.ResponseWriter, r *http.Request) (api.TraceCorrespondences, bool) {
	var q api.TraceCorrespondences
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || json.Unmarshal(data, &q, json.RejectUnknownMembers(true)) != nil {
		return q, false
	}
	for _, field := range []string{q.Model.SnapshotKey, q.Model.ModelEntry, q.Repository.SnapshotKey, q.Selection} {
		if strings.TrimSpace(field) == "" {
			return q, false
		}
	}
	return q, q.EndpointKind == "actionEndpoint" || q.EndpointKind == "functionEndpoint"
}

func (p *pairing) traceAllowed(ctx context.Context, r *http.Request, project Project) bool {
	if _, err := project.ReadSettings(ctx); err != nil {
		p.revoke()
	}
	return p.valid(r) && traceEnabled() && ctx.Err() == nil
}

func (p *pairing) trace(project Project) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !p.valid(r) || project.Trace == nil || !traceEnabled() {
			failure(w, 403, "Open a project with model and code tracing enabled.")
			return
		}
		query, ok := parseTrace(w, r)
		if !ok {
			failure(w, 400, "Provide both snapshots, a model entry and an action or function.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		if !p.traceAllowed(ctx, r, project) {
			failure(w, 403, "Reopen this project to verify access.")
			return
		}
		result, err := project.Trace(ctx, query)
		if !p.traceAllowed(ctx, r, project) || err != nil {
			failure(w, 503, "Trace unavailable. Check project access and both snapshots.")
			return
		}
		respond(w, 200, result)
	}
}
