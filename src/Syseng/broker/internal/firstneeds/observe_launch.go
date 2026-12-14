package firstneeds

import (
	"context"
	"crypto/rand"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Observe requires proof from both enrolled processes before the gateway
// compares the independently witnessed fingerprint with the actual call.
func (c *Controller) Observe(ctx context.Context, id, attempt, fp string) (api.AgentAttempt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var empty api.AgentAttempt
	if id == "" || attempt == "" || fp == "" {
		return empty, ErrUnverified
	}
	if err := c.inspect(ctx, c.control); err != nil {
		return empty, err
	}
	x := bc.EvidenceExchange{InvocationId: id, RequestId: rand.Text()}
	q := Request{Purpose: "admit", Exchange: x, Interview: owner.FirstNeedsOrderObservations{Caller: c.spec.Caller, Exchange: x, AdmittedAttemptId: attempt, InterviewFingerprint: fp}}
	for n := range c.peers {
		if _, err := c.prove(ctx, q, n); err != nil {
			return empty, err
		}
	}
	if err := c.claimAttempt(ctx, q); err != nil {
		return empty, err
	}
	c.last = q
	return api.AgentAttempt{Caller: c.spec.Caller, ProfileId: c.spec.Profile, Operation: "syseng_design", ActualRoute: "syseng_design", AttemptId: attempt, RequestFingerprint: &fp}, nil
}
