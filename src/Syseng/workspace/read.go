package workspace

import (
	"context"
	"net/http"
	"time"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (p *pairing) readDesign(project Project) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if project.ReadDesign == nil || project.DesignID == "" {
			failure(w, 403, "Open an enrolled design to refresh it.")
			return
		}
		var q api.ReadWorkspace
		if !decodeRequest(w, r, &q) || q.DesignId != project.DesignID {
			failure(w, 400, "Select this project's current design.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		result, err := project.ReadDesign(ctx, q)
		if err != nil || ctx.Err() != nil || !p.valid(r) || !enabled() || result.DesignId == nil || *result.DesignId != q.DesignId || result.Revision == nil {
			failure(w, 409, "The design changed or access expired. Refresh or reopen the project.")
			return
		}
		respond(w, 200, result)
	}
}
