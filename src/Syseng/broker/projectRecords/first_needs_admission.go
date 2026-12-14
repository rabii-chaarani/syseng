package projectRecords

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validateFirstAdmission(a api.AgentAttempt, state firstState, ad bc.UC01FirstNeedsWriterAdmission) error {
	k := ad.Key
	expected := firstState{Base: k.Base, Version: ad.ExpectedFirstStateVersion, ProofID: k.ProofId, ProofRevision: k.ProofRevision, PolicyRevision: k.PolicyRevision}
	if expected != state || k.Caller != a.Caller || ad.ManagedSession.Exchange != k.Exchange {
		return errFirstState
	}
	if a.RequestFingerprint == nil || k.InterviewFingerprint != *a.RequestFingerprint || k.AdmittedAttemptId != a.AttemptId {
		return errFirstState
	}
	if k.ReservationId == "" || k.EffectId == "" || !validInitialOrder(k.Schedule) {
		return errFirstState
	}
	return nil
}
