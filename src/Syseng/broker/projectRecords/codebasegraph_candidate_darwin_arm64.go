//go:build syseng_codebasegraph

package projectRecords

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"encoding/json"
)

type N1Candidate struct {
	Consent CodebaseGraphConsent
	Anchor  DraftRuleAnchor
	Package []byte
}

func (p *N1Pending) build(c CodebaseGraphConsent, signature []byte) (N1Candidate, error) {
	id, err := c.identity()
	if err != nil {
		return N1Candidate{}, err
	}
	enrollment, err := p.seal("enrollment", draftRuleEnrollment{pilotProject, pilotEngineer, id, c.EngineerKey})
	if err != nil {
		return N1Candidate{}, err
	}
	policyBody, err := json.Marshal(n1Policy(id))
	if err != nil {
		return N1Candidate{}, err
	}
	policy := &draftRuleSigned{Body: policyBody, Signature: signature}
	tr, err := p.seal("transition", draftRuleTransition{
		Generation: 1, Project: pilotProject, RecordsPath: pilotRecords, Status: "active", Activation: "activation-1",
		EnrollmentDigest: signedDraftDigest(enrollment), PolicyDigest: signedDraftDigest(policy),
	})
	if err != nil {
		return N1Candidate{}, err
	}
	raw, err := json.Marshal(draftRuleBundle{enrollment, policy, *tr})
	anchor := DraftRuleAnchor{bytes.Clone(p.issuer.root), 1, draftDigest(tr.Body), pilotProject, pilotSnapshot, pilotEntry}
	return N1Candidate{c, anchor, raw}, err
}

func (p *N1Pending) seal(domain string, value any) (*draftRuleSigned, error) {
	body, err := json.Marshal(value)
	if err != nil || !p.live() {
		return nil, errDraftDenied
	}
	sig, err := p.issuer.signer.Sign(rand.Reader, draftRuleMessage(domain, body), crypto.Hash(0))
	if err != nil {
		return nil, errDraftDenied
	}
	return &draftRuleSigned{body, sig}, nil
}
