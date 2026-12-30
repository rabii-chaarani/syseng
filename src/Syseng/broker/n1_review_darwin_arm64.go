//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"net"
	"os"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

const n1ReviewDirectory = n1InstallRoot + "/review"
const n1ReviewSocket = n1ReviewDirectory + "/needs.sock"

var n1BrokerRole = n1Role{uid: 461, gid: 461, path: n1InstallRoot + "/broker"}

func n1EngineerBinding(token darwinAuditToken) [32]byte {
	data, _ := binary.Append([]byte("syseng/first-needs/engineer/v1\x00"), binary.BigEndian, token)
	return sha256.Sum256(data)
}

// The engineer opens a dedicated bootstrap connection before requesting a
// review. Every subsequent command must carry the same OS audit token.
func (b n1BrokerStart) runWithReview(ctx context.Context, listener *net.UnixListener, bootstrap *net.UnixConn) error {
	if ctx == nil || ctx.Err() != nil || b.live == nil || b.timeout <= 0 || listener == nil || listener.Addr().String() != n1ReviewSocket || !observationwire.NativeDraftEnabled() || os.Getenv(engineerReviewEnabledEnv) != "1" {
		return errNeedsUnavailable
	}
	peer, check, err := pinN1Service(bootstrap, true, n1BrokerRole, n1ReviewSocket)
	if err != nil || n1EngineerBinding(peer.token) != b.launch.Engineer {
		return errNeedsUnavailable
	}
	live := b.live
	link := n1Wire{ctx: ctx, conn: bootstrap, current: check}
	b.live = func() bool { return live() && link.idle() }
	resolver, err := NewDarwinUnixPeerResolver(DarwinUnixPeerResolverConfig{ProjectID: b.launch.Spec.Caller.ProjectId, ProcessImageCDHash: peer.process.CodeHash})
	if err != nil {
		return err
	}
	if err = resolver.Admit(ctx, bootstrap, "console-501", api.CallerRoleEngineer); err != nil {
		return err
	}
	m, err := b.open(ctx)
	if err != nil {
		return err
	}
	defer m.Close()
	cfg := NativeGoSourceConfig{
		Enabled: true, DesignEnabled: true, Caller: m.spec.Caller, ProfileID: m.spec.Profile,
		SessionID: first.Digest(m.spec.Bytes()), RecordsPath: m.spec.Records,
		ScratchParent: first.N1StoreRoot + "/scratch", SysMLExecutable: n1InstallRoot + "/sysml",
		HostPID: b.launch.Host.PID, AdapterPID: b.launch.Adapter.PID, UID: 501,
		InvocationTimeout: b.timeout, DraftRuleAnchor: &b.candidate.Anchor,
	}
	if !m.matchesNeeds(cfg) {
		return errNeedsUnavailable
	}
	d := nativeNeedsDeployment{socket: n1ReviewSocket, resolver: resolver, bootstrap: bootstrap, inventory: initialNeedsInventory{consent: b.candidate.Consent, bundle: b.candidate.Package, reviewed: b.inventory}}
	n, err := m.prepareNativeNeeds(ctx, cfg, d)
	if err != nil {
		return err
	}
	if err = n.activate(ctx); err != nil {
		return err
	}
	defer n.ready.Store(false)
	return b.serveReviewAndDesign(m.lifetime, n, listener, bootstrap)
}

func (b n1BrokerStart) serveReviewAndDesign(parent context.Context, n *nativeNeeds, listener *net.UnixListener, bootstrap *net.UnixConn) error {
	handlers, err := n.reviewHandlers()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	done := make(chan error, 2)
	go func() { done <- serveUnixPeers(ctx, listener, n.resolve, handlers) }()
	go func() { done <- b.serveDesign(ctx, n, bootstrap) }()
	err = <-done
	cancel()
	<-done
	return err
}
