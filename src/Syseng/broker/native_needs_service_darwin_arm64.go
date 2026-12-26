package broker

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var errNeedsUnavailable = errors.New("protected initial Needs session unavailable")

// Only the managed launcher has the enrolled bootstrap connection. No session
// configuration or request can assign a role or supply classification evidence.
type nativeNeedsDeployment struct {
	socket    string
	resolver  *DarwinUnixPeerResolver
	bootstrap *net.UnixConn
	inventory initialNeedsInventory
}

type nativeNeeds struct {
	installation           *managedInstallation
	records                pr.DraftWriter
	inventory              func(adapter.Adapter) designwork.Open
	reviewer               api.AuthenticatedCaller
	resolver               *DarwinUnixPeerResolver
	token                  darwinAuditToken
	socket, sysml, scratch string
	bound                  os.FileInfo
	ready                  atomic.Bool
	mu                     sync.Mutex
	spent                  bool
	transaction            dc.ReviewTransaction
	timeout                time.Duration
	sites                  map[string]adapter.NeedsNameSite
	failure                *needsFailure
}

func (m *managedInstallation) serveNativeNeeds(ctx context.Context, cfg NativeGoSourceConfig, d nativeNeedsDeployment, ready func() error) error {
	if m == nil || m.reader == nil || ctx == nil || ready == nil || !m.serving.TryLock() {
		return errNeedsUnavailable
	}
	defer m.serving.Unlock()
	if !m.matchesNeeds(cfg) || d.bootstrap == nil || d.resolver == nil || d.socket == "" {
		return errNeedsUnavailable
	}
	return m.runNeedsSockets(ctx, cfg, d, ready)
}

func (m *managedInstallation) runNeedsSockets(ctx context.Context, cfg NativeGoSourceConfig, d nativeNeedsDeployment, ready func() error) error {
	n, err := m.prepareNativeNeeds(ctx, cfg, d)
	if err != nil {
		return err
	}
	scope := CodexAttemptSession{Caller: cfg.Caller, ProfileID: cfg.ProfileID, SessionID: cfg.SessionID}
	attempts := &CodexAttemptRoutes{lifetime: ctx, scope: scope, owner: m.gate, slots: make(map[string]*codexAttemptSlot), observationPairTimeout: cfg.InvocationTimeout}
	routes := nativeGoSourceRoutes{needs: n, attempts: attempts, policy: m.store, timeout: cfg.InvocationTimeout}
	return serveNativeGoSourceSockets(ctx, cfg, routes, ready)
}

func (d nativeNeedsDeployment) bindEngineer(ctx context.Context, m *managedInstallation, cfg NativeGoSourceConfig, w pr.DraftWriter, provider func(adapter.Adapter) designwork.Open, principal string, sites map[string]adapter.NeedsNameSite) (*nativeNeeds, error) {
	token, err := darwinUnixPeerToken(d.bootstrap)
	if err != nil || int(token[5]) == cfg.HostPID || int(token[5]) == cfg.AdapterPID {
		return nil, errNeedsUnavailable
	}
	reviewer, err := d.resolver.Resolve(ctx, d.bootstrap)
	if err != nil || reviewer != (api.AuthenticatedCaller{PrincipalId: principal, ProjectId: cfg.Caller.ProjectId, Role: api.CallerRoleEngineer}) {
		return nil, errNeedsUnavailable
	}
	return &nativeNeeds{
		installation: m, records: w, inventory: provider, sites: sites,
		reviewer: reviewer, resolver: d.resolver, token: token, socket: d.socket,
		sysml: cfg.SysMLExecutable, scratch: cfg.ScratchParent, timeout: cfg.InvocationTimeout,
	}, nil
}

func (m *managedInstallation) matchesNeeds(c NativeGoSourceConfig) bool {
	s := m.spec
	return c.Enabled && c.DesignEnabled && !c.PlanningEnabled && len(c.Policies) == 0 && c.InvocationTimeout > 0 && nativeGoDispatchSession(c).valid() &&
		c.Caller == s.Caller && c.ProfileID == s.Profile && c.RecordsPath == s.Records &&
		int64(c.AdapterPID) == s.Roles[0].PID && int64(c.HostPID) == s.Roles[1].PID && nativeSourceExecutable(c.SysMLExecutable)
}

func (m *managedInstallation) prepareNativeNeeds(ctx context.Context, cfg NativeGoSourceConfig, d nativeNeedsDeployment) (*nativeNeeds, error) {
	w := nativeDraftWriter(cfg, m.store)
	if w == nil {
		return nil, errNeedsUnavailable
	}
	w.Anchor.Root = bytes.Clone(w.Anchor.Root)
	base := m.spec.State.Base
	inventory, err := d.resolveInventory(m, w.Anchor)
	if err != nil {
		return nil, errNeedsUnavailable
	}
	provider, err := inventory.BindInitial(base, w.Anchor.TransitionDigest)
	if err != nil {
		return nil, errNeedsUnavailable
	}
	principal, err := w.DraftEngineer(ctx, base)
	if err != nil {
		return nil, errNeedsUnavailable
	}
	return d.bindEngineer(ctx, m, cfg, *w, provider, principal, inventory.NameSites())
}
