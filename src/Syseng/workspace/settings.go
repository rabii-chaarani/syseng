package workspace

import (
	"context"
	"encoding/json/v2"
	"net/http"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func decodeRequest(w http.ResponseWriter, r *http.Request, command any) bool {
	return json.UnmarshalRead(http.MaxBytesReader(w, r.Body, 1<<20), command, json.RejectUnknownMembers(true)) == nil
}

func (p *pairing) replace(project Project) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !p.valid(r) || project.ReplaceSettings == nil {
			failure(w, 403, "Reopen the project with engineer confirmation enabled.")
			return
		}
		var cmd api.ReplaceApprovalPoints
		if !decodeRequest(w, r, &cmd) || cmd.Selection.Points == nil || cmd.ExpectedRevision == "" {
			failure(w, 400, "Choose a preset or an explicit set of approval points.")
			return
		}
		p.mu.Lock()
		deadline := p.deadline
		p.mu.Unlock()
		ctx, cancel := context.WithDeadline(r.Context(), deadline)
		defer cancel()
		if !p.valid(r) {
			failure(w, 403, "Reopen the workspace to change settings.")
			return
		}
		saved, err := project.ReplaceSettings(ctx, cmd)
		if err != nil || !p.valid(r) {
			failure(w, 409, "Could not confirm the change. Review the current settings and try again.")
			return
		}
		respond(w, 200, map[string]any{"settings": saved})
	}
}
