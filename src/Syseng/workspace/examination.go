package workspace

import (
	"context"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"net/http"
	"slices"
	"time"
)

func examinationRequest(w http.ResponseWriter, r *http.Request, start bool, pin string) api.EngineerCall {
	if start {
		var q api.StartExamination
		if decodeRequest(w, r, &q) && q.Scope != "" && q.Repository.SnapshotKey == pin {
			return q
		}
	} else {
		var q api.ReadExamination
		if decodeRequest(w, r, &q) && q.IntakeId != "" {
			return q
		}
	}
	return nil
}

func matchesSelection(out api.WorkspaceStatus, q api.EngineerCall, pin string) bool {
	ref := out.ExaminationIntake
	if ref == nil || ref.Id == "" || out.SourceRevision == nil || *out.SourceRevision != pin {
		return false
	}
	switch cmd := q.(type) {
	case api.StartExamination:
		return ref.Scope == cmd.Scope && slices.Equal(ref.Intent, cmd.Intent)
	case api.ReadExamination:
		return ref.Id == cmd.IntakeId
	}
	return false
}

func (p *pairing) examination(project Project, start bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !p.valid(r) || project.Examine == nil || project.SnapshotID == "" {
			failure(w, 403, "Open the enrolled workspace to examine a repository.")
			return
		}
		q := examinationRequest(w, r, start, project.SnapshotID)
		if q == nil {
			failure(w, 400, "Select the enrolled repository revision and scope.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		result, err := project.Examine(ctx, q)
		if err != nil || ctx.Err() != nil || !p.valid(r) || !enabled() || !matchesSelection(result, q, project.SnapshotID) {
			failure(w, 409, "The selection could not be verified. Check the scope, saved intent and project access.")
			return
		}
		respond(w, 200, result)
	}
}
