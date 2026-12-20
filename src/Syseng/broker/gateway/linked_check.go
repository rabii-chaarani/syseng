package gateway

import (
	"context"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
	review "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// LinkedCheck is trusted broker configuration, never decoded from a request.
// Execute supervises one isolated check and returns evidence, never a verdict.
type LinkedCheck struct {
	Caller     api.AuthenticatedCaller
	Model      api.ModelSelection
	Repository api.SnapshotSelection
	Behaviour  string
	Target     bc.VerificationTarget
	Authorize  func(context.Context, string, bc.VerificationTarget) bool
	Execute    func(context.Context, bc.VerificationTarget) bc.RunnerObservation
	Assess     owner.AssessCheck
}

// CheckAdmission carries one invocation and its single-use launch authority.
type CheckAdmission struct {
	ingress      context.Context
	lifetime     context.Context
	claimed      *atomic.Bool
	registration LinkedCheck
	dispatch     bc.WorkflowDispatch
	resolution   review.ResolutionEvidence
}
