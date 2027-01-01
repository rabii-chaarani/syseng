package workspace

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"io"
	"net/http"
	"sync"
	"time"
)

type pairing struct {
	mu           sync.Mutex
	key, session string
	deadline     time.Time
}

func (p *pairing) accept(r *http.Request, exchange bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	expected := p.session
	if exchange {
		expected = p.key
	}
	if expected == "" || !time.Now().Before(p.deadline) || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+expected)) != 1 {
		return false
	}
	if exchange {
		p.key = ""
		p.session = rand.Text()
		p.deadline = time.Now().Add(30 * time.Minute)
	}
	return true
}

func emptyRequest(r *http.Request) bool {
	b, err := io.ReadAll(io.LimitReader(r.Body, 3))
	return err == nil && string(b) == "{}"
}

func (p *pairing) exchange(w http.ResponseWriter, r *http.Request) {
	if !emptyRequest(r) || !p.accept(r, true) {
		failure(w, 403, "This launch link is invalid or expired. Open a new workspace.")
		return
	}
	p.mu.Lock()
	session := p.session
	p.mu.Unlock()
	respond(w, 200, map[string]string{"session": session})
}

func (p *pairing) settings(read ReadSettings) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !emptyRequest(r) || !p.accept(r, false) {
			failure(w, 403, "The project session is unavailable. Open a new workspace.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		settings, err := read(ctx)
		if err != nil {
			// A later enrollment must never reactivate this tab.
			p.mu.Lock()
			p.session = ""
			p.mu.Unlock()
			failure(w, 503, "The broker could not verify this session. Open a new workspace.")
			return
		}
		if !p.accept(r, false) {
			failure(w, 403, "The session expired. Open a new workspace.")
			return
		}
		respond(w, 200, map[string]any{"settings": settings, "canEdit": false})
	}
}
