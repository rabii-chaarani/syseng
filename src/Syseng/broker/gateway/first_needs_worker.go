package gateway

import "slices"

// The installed verifier establishes confinement before returning a
// worker observation. Keep it bound to the exact daemon and private call.
func validFirstWorker(g FirstUseGrant) bool {
	w := g.Worker
	if w == nil {
		return !g.WorkerRequired
	}
	a := w.Admitted
	if a.Daemon != g.Session.Dispatch.Enrollment.Daemon || a.ProjectId != g.State.Base.Scope.ProjectId || a.Exchange != g.Request.Exchange {
		return false
	}
	required := []string{w.WorkerLifetimeIdentity, a.ExecutableIdentity, a.WorkerPolicyId, a.Exchange.RequestId}
	return w.WorkerProcessId > 0 && w.WorkerEffectiveUserId != a.Daemon.EffectiveUserId && !slices.Contains(required, "") &&
		w.ObservedExecutableIdentity == a.ExecutableIdentity && w.ObservedWorkerPolicyId == a.WorkerPolicyId
}
