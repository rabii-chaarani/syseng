//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"os"
	"reflect"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// The two endpoint objects used for transport are also the controller's
// authenticated peers. Neither a Unix dispatch nor an MCP argument can
// supply an observed attempt.
func (b n1BrokerStart) serveDesign(ctx context.Context, n *nativeNeeds, bootstrap *net.UnixConn) error {
	if n == nil || n.installation == nil || !n.live(ctx) || !observationwire.NativeDraftEnabled() || os.Getenv(engineerReviewEnabledEnv) != "1" {
		return errNeedsUnavailable
	}
	var lanes n1Lanes
	for i, p := range b.peers {
		endpoint, ok := p.(*first.N1MachEndpoint)
		if !ok || endpoint == nil {
			return errNeedsUnavailable
		}
		lanes[i] = endpoint
	}
	m := n.installation
	scope := CodexAttemptSession{Caller: m.spec.Caller, ProfileID: m.spec.Profile, SessionID: first.Digest(m.spec.Bytes())}
	attempts := &CodexAttemptRoutes{lifetime: ctx, scope: scope, owner: m.gate, slots: make(map[string]*codexAttemptSlot)}
	routes := nativeGoSourceRoutes{needs: n, managed: m.profile(), attempts: attempts, policy: m.store, timeout: n.timeout}
	transition := b.reviewTransition(bootstrap)
	for ctx.Err() == nil {
		w := &nativeSourceWriter{}
		err := routes.nextDesign(ctx, lanes, w)
		ready, result := transition.finish(ctx, n, w, err, m.controller.WithActive)
		if ready {
			return errors.Join(result, n1ReviewDone(ctx, bootstrap))
		}
		if result != nil {
			return result
		}
	}
	return ctx.Err()
}

func (routes nativeGoSourceRoutes) nextDesign(ctx context.Context, lanes n1Lanes, writer *nativeSourceWriter) error {
	return lanes.pair(ctx, routes.attempts, func(d api.AgentDispatch, observed api.AgentAttempt) error {
		work, cancel := context.WithTimeout(ctx, routes.timeout)
		defer cancel()
		n := routes.needs
		call, ok := d.Request.(api.DesignCall)
		if !ok || !n.live(work) || (call.Draft != nil && call.Draft.StageName != "Needs") {
			return errNeedsUnavailable
		}
		fp, err := observationwire.NativeDesignFingerprint(call)
		if err != nil || observed.RequestFingerprint == nil || *observed.RequestFingerprint != fp {
			return errNeedsUnavailable
		}
		id := "source-" + rand.Text()
		m := n.installation
		attested, err := m.controller.Observe(work, id, d.Attempt.AttemptId, fp)
		if err != nil || !reflect.DeepEqual(attested, observed) {
			return errNeedsUnavailable
		}
		*writer = nativeSourceWriter{peer: work, observer: work, attested: m, invocationID: id, attemptID: observed.AttemptId}
		writer.deliverDesign = func(fence context.Context, effect string, body []byte) error {
			if !n.live(fence) {
				return errNeedsUnavailable
			}
			return lanes.publish(fence, routes.attempts.scope.SessionID, observed.AttemptId, effect, body)
		}
		_, err = routes.runDesignInvocation(work, d, observed, id, writer)
		return err
	})
}
