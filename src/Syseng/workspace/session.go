package workspace

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"sync"
	"time"
)

// The launch key and tab session never overlap. One mutex covers both
// credentials so concurrent opens cannot redeem the same link.
type pairing struct {
	mu           sync.Mutex
	key, session string
	deadline     time.Time
}

// Callers hold mu while checking the deadline and the active credential.
func (p *pairing) matches(r *http.Request, expected string) bool {
	if expected == "" || !time.Now().Before(p.deadline) {
		return false
	}
	supplied := []byte(r.Header.Get("Authorization"))
	return subtle.ConstantTimeCompare(supplied, []byte("Bearer "+expected)) == 1
}

func (p *pairing) valid(r *http.Request) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.matches(r, p.session)
}

func (p *pairing) redeem(r *http.Request) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.matches(r, p.key) {
		return ""
	}
	p.key = ""
	p.session = rand.Text()
	p.deadline = time.Now().Add(30 * time.Minute)
	return p.session
}

// A later enrollment must never reactivate this tab.
func (p *pairing) revoke() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.session = ""
}
