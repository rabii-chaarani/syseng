package projectRecords

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// DraftRuleAnchor is supplied by the protected native executable, outside session configuration.
type DraftRuleAnchor struct {
	Root                     ed25519.PublicKey
	Generation               uint64
	TransitionDigest         string
	Project, Snapshot, Entry string
}

type draftRuleSigned struct {
	Body      []byte `json:"body"`
	Signature []byte `json:"signature"`
}

type draftRuleBundle struct {
	Enrollment *draftRuleSigned `json:"enrollment,omitempty"`
	Policy     *draftRuleSigned `json:"policy,omitempty"`
	Transition draftRuleSigned  `json:"transition"`
}

type draftRuleTransition struct {
	Generation       uint64 `json:"generation"`
	Project          string `json:"project"`
	RecordsPath      string `json:"recordsPath"`
	Status           string `json:"status"`
	Activation       string `json:"activation"`
	EnrollmentDigest string `json:"enrollmentDigest"`
	PolicyDigest     string `json:"policyDigest"`
}

type draftRuleEnrollment struct {
	Project     string `json:"project"`
	Engineer    string `json:"engineer"`
	Enrollment  string `json:"enrollment"`
	EngineerKey []byte `json:"engineerKey"`
}

type draftRulePolicy struct {
	Project    string `json:"project"`
	Engineer   string `json:"engineer"`
	Enrollment string `json:"enrollment"`
	Activation string `json:"activation"`
	PolicyID   string `json:"policyID"`
	Revision   string `json:"revision"`
	Snapshot   string `json:"snapshot"`
	Entry      string `json:"entry"`
	Rules      []byte `json:"rules"`
}

func canonicalDraftRuleJSON[T any](data []byte) (T, error) {
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return value, errors.New("invalid draft rule JSON")
	}
	canonical, err := json.Marshal(value)
	if err != nil || !bytes.Equal(data, canonical) {
		return value, errors.New("draft rule JSON is not canonical")
	}
	return value, nil
}

func draftDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func signedDraftDigest(envelope *draftRuleSigned) string {
	data, _ := json.Marshal(envelope)
	return draftDigest(data)
}

func draftRuleMessage(domain string, body []byte) []byte {
	return append([]byte("syseng/uc01/"+domain+"/v1\x00"), body...)
}

func readSignedDraftRule[T any](envelope *draftRuleSigned, key ed25519.PublicKey, domain, signer string) (T, error) {
	var empty T
	if envelope == nil || len(key) != ed25519.PublicKeySize ||
		!ed25519.Verify(key, draftRuleMessage(domain, envelope.Body), envelope.Signature) {
		return empty, fmt.Errorf("invalid %s signature for draft rules", signer)
	}
	return canonicalDraftRuleJSON[T](envelope.Body)
}

func validDraftIdentity(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && !strings.ContainsRune(value, 0)
}

func verifyDraftRulePackage(data []byte, anchor DraftRuleAnchor, recordsPath string, requireCurrent bool) (draftRuleTransition, error) {
	bundle, err := canonicalDraftRuleJSON[draftRuleBundle](data)
	if err != nil {
		return draftRuleTransition{}, err
	}
	transition, err := readSignedDraftRule[draftRuleTransition](&bundle.Transition, anchor.Root, "transition", "installer")
	if err != nil {
		return transition, err
	}
	if transition.Generation == 0 || !validDraftIdentity(anchor.Project) || transition.Project != anchor.Project ||
		transition.RecordsPath != recordsPath || !validDraftIdentity(transition.Activation) {
		return transition, errors.New("draft rule package does not match protected deployment")
	}
	if requireCurrent && (transition.Generation != anchor.Generation || draftDigest(bundle.Transition.Body) != anchor.TransitionDigest) {
		return transition, errors.New("draft rule package is not current for the protected deployment")
	}
	switch transition.Status {
	case "retired":
		if bundle.Enrollment != nil || bundle.Policy != nil || transition.EnrollmentDigest != "" || transition.PolicyDigest != "" {
			return transition, errors.New("retired draft authority cannot carry active rule material")
		}
		return transition, nil
	case "active":
		return transition, verifyActiveDraftRulePackage(bundle, transition, anchor, requireCurrent)
	default:
		return transition, errors.New("unsupported protected draft rule transition")
	}
}

func verifyActiveDraftRulePackage(bundle draftRuleBundle, transition draftRuleTransition, anchor DraftRuleAnchor, requireCurrent bool) error {
	if transition.Activation != fmt.Sprintf("activation-%d", transition.Generation) {
		return errors.New("draft rule activation does not match its protected generation")
	}
	if bundle.Enrollment == nil || signedDraftDigest(bundle.Enrollment) != transition.EnrollmentDigest {
		return errors.New("draft rule enrollment digest does not match the installer transition")
	}
	if bundle.Policy == nil || signedDraftDigest(bundle.Policy) != transition.PolicyDigest {
		return errors.New("draft rule policy digest does not match the installer transition")
	}
	enrollment, err := readSignedDraftRule[draftRuleEnrollment](bundle.Enrollment, anchor.Root, "enrollment", "installer")
	if err != nil {
		return err
	}
	policy, err := readSignedDraftRule[draftRulePolicy](bundle.Policy, enrollment.EngineerKey, "policy", "engineer")
	if err != nil {
		return err
	}
	if enrollment.Project != anchor.Project || policy.Project != enrollment.Project ||
		!validDraftIdentity(enrollment.Engineer) || policy.Engineer != enrollment.Engineer ||
		!validDraftIdentity(enrollment.Enrollment) || policy.Enrollment != enrollment.Enrollment ||
		policy.Activation != transition.Activation || !validDraftIdentity(policy.PolicyID) || !validDraftIdentity(policy.Revision) {
		return errors.New("draft rule policy does not match the protected engineer enrollment")
	}
	if !validDraftIdentity(policy.Snapshot) || !validDraftIdentity(policy.Entry) ||
		requireCurrent && (policy.Snapshot != anchor.Snapshot || policy.Entry != anchor.Entry) {
		return errors.New("draft rule policy does not match the registered scope")
	}
	if err := checkPilotPolicy(transition.RecordsPath, anchor, enrollment, policy); err != nil {
		return err
	}
	return verifyDraftRules(policy.Rules)
}
