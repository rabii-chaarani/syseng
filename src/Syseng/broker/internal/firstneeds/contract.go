// Package firstneeds defines the private boundary between the managed
// deployment verifier, Gateway and Project Records. No public wire type or
// deployment configuration can supply an Authority.
package firstneeds

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
)

// State is the independently provisioned first-use counterpart. Absence is
// not an unused grant. Its version is distinct from the resulting Design.
type State struct {
	Base                                            bc.BoundModelSelection
	Version, ProofID, ProofRevision, PolicyRevision string
}

type Request struct {
	Interview owner.FirstNeedsOrderObservations
	Exchange  bc.EvidenceExchange
	Purpose   string
	Reference string
}

type Grant struct {
	beforeEntry func(bc.UC01FirstNeedsEffectKey) error
	Request     Request
	State       State
	Session     bc.UC01ManagedFirstNeedsSession
	Ordinary    bool
	// Required if a worker supplied any fact used for this admission.
	WorkerRequired bool
	Worker         *bc.UC01ManagedWorkerObservation
}

// Authority must authenticate both installed lanes and their one-use
// challenges, verify immutable input and worker confinement, and consult
// the independent current generation outside both restore domains. It
// holds authority against revocation through the synchronous callback.
// It must reject missing, stale or replayed evidence and a rolled-back
// reservation journal. No implementation is selected by ordinary startup.
type Authority interface {
	WithVerified(context.Context, Request, func(Grant) error) error
}
