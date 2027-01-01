package workspace

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
)

func (p *pairing) projections() func(http.HandlerFunc) http.HandlerFunc {
	busy := make(chan struct{}, 1)
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !p.valid(r) {
				failure(w, 403, "Reopen this workspace to view a model.")
				return
			}
			select {
			case busy <- struct{}{}:
				defer func() { <-busy }()
			default:
				failure(w, 409, "Another model is being resolved. Wait for it to finish.")
				return
			}
			next(w, r)
		}
	}
}

func (p *pairing) importModel(project Project) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var batch struct {
			Files []bc.SourceFile `json:"files"`
		}
		err := json.UnmarshalRead(http.MaxBytesReader(w, r.Body, 8<<20), &batch, json.RejectUnknownMembers(true))
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			failure(w, 413, "The encoded selection exceeds 8 MiB. Choose a smaller model folder.")
			return
		}
		if err != nil || len(batch.Files) == 0 {
			failure(w, 400, "Choose SysML source files or a model folder.")
			return
		}
		if _, err := project.ReadSettings(r.Context()); err != nil {
			p.revoke()
			failure(w, 403, "Project access expired.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		rows, err := gateway.ImportWorkspaceModel(ctx, batch.Files)
		if ctx.Err() != nil {
			failure(w, 504, "OpenSysML did not complete within five minutes.")
			return
		}
		if _, check := project.ReadSettings(r.Context()); check != nil {
			p.revoke()
		}
		if !enabled() || !p.valid(r) {
			failure(w, 403, "Project access expired.")
			return
		}
		if err != nil {
			failure(w, 422, err.Error())
			return
		}
		respond(w, 200, rows)
	}
}
