//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"sync/atomic"
)

// N1Stores is private to the installed broker. Its zero value has no
// authority. An enrollment receipt or a re-opened store cannot create it.
type N1Stores struct {
	fresh     *atomic.Bool
	launch    N1Launch
	spec      installation
	files     n1AuthorityFiles
	candidate N1Candidate
	inventory []byte
	live      func() bool
	lock      func(context.Context) (func(), error)
}

func n1Manifest(s installation) string { return first.Digest(s.Bytes()) }

func (s *N1Stores) current(ctx context.Context) error {
	if ctx.Err() != nil || !s.live() || s.files.verifySupplied(s.candidate, s.inventory) != nil || !s.live() {
		return errInstallation
	}
	return ctx.Err()
}

func (s *N1Stores) Acquire(ctx context.Context) (func(), error) {
	if s == nil || s.lock == nil || s.live == nil || ctx == nil || ctx.Err() != nil {
		return nil, errInstallation
	}
	release, err := s.lock(ctx)
	if err != nil || release == nil {
		return nil, errInstallation
	}
	if err = s.current(ctx); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

// n1Creation belongs to a single fresh launch. The installer also consumes
// its independent permission before acknowledging the broker request.
type n1Creation struct {
	finish   func() error
	used     *atomic.Bool
	active   func() bool
	session  *N1Stores
	manifest string
	consume  func(context.Context) error
}

func (g *n1Creation) apply(ctx context.Context, s *N1Stores, install func() error) error {
	if g == nil || g.used == nil || g.used.Swap(true) {
		return errInstallation
	}
	if s == nil || s != g.session || g.manifest != n1Manifest(s.spec) || g.consume == nil || install == nil || ctx == nil || ctx.Err() != nil {
		return errInstallation
	}
	if err := g.consume(ctx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return install()
}
