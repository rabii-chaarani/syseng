// Package workspace serves a single project's packaged graphical client.
package workspace

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"time"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Project binds the tab to operations supplied by the trusted launcher.
type Project struct {
	SnapshotID      string
	Scope           string
	Examine         func(context.Context, api.EngineerCall) (api.WorkspaceStatus, error)
	DesignID        string
	ReadDesign      func(context.Context, api.ReadWorkspace) (api.WorkspaceStatus, error)
	ReadSettings    ReadSettings
	ReplaceSettings func(context.Context, api.ReplaceApprovalPoints) (api.ApprovalSettings, error)
	Trace           TraceLookup
}
type TraceLookup func(context.Context, api.TraceCorrespondences) (api.CorrespondenceReply, error)
type ReadSettings func(context.Context) (api.ApprovalSettings, error)

// Open binds one short-lived tab to a broker-provided read channel.
// Browser pairing carries no engineer identity or permission to approve.
func Open(origin string, assets fs.FS, project Project) (http.Handler, string, error) {
	host, ok := strings.CutPrefix(origin, "http://")
	addr, err := netip.ParseAddrPort(host)
	if !ok || err != nil || !addr.Addr().IsLoopback() || addr.Port() == 0 || assets == nil || project.ReadSettings == nil || !enabled() {
		return nil, "", errors.New("workspace requires an enabled loopback endpoint and broker")
	}
	key := rand.Text()
	p := &pairing{key: key, deadline: time.Now().Add(2 * time.Minute)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/pair", p.exchange)
	mux.HandleFunc("POST /api/readApprovalPoints", p.settings(project))
	mux.HandleFunc("POST /api/replaceApprovalPoints", p.replace(project))
	projection := p.projections()
	mux.HandleFunc("POST /api/readWorkspace", projection(p.readDesign(project)))
	mux.HandleFunc("POST /api/startExamination", p.examination(project, true))
	mux.HandleFunc("POST /api/readExamination", p.examination(project, false))
	mux.HandleFunc("POST /api/trace", p.trace(project))
	mux.HandleFunc("POST /api/importModel", projection(p.importModel(project)))
	mux.HandleFunc("POST /api/", func(w http.ResponseWriter, r *http.Request) {
		failure(w, http.StatusForbidden, "This operation needs an enabled engineer channel.")
	})
	mux.Handle("GET /", http.FileServerFS(assets))
	return local(origin, mux), origin + "/#" + key, nil
}

func enabled() bool { return os.Getenv("SYSENG_ENABLE_WORKSPACE") == "1" }

func local(origin string, mux http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'")
		if !enabled() || origin != "http://"+r.Host {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodPost && (r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json") {
			failure(w, http.StatusForbidden, "Reopen the workspace from this project.")
			return
		}
		mux.ServeHTTP(w, r)
	}
}

func respond(w http.ResponseWriter, code int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "Invalid broker reply", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(body)
}

func failure(w http.ResponseWriter, code int, reason string) {
	respond(w, code, map[string]string{"reason": reason})
}
