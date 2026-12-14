// Package gates validates immutable, structured evidence before a task or stage
// can cross its delivery gate.
package gates

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const schemaVersion = 1

// Validate validates one phase receipt. evidence and redEvidence are JSON
// receipt contents, not filenames. Green requires the original Red receipt in
// redEvidence; every other phase requires redEvidence to be empty.
func Validate(phase, evidence, redEvidence string) error {
	if !supportedPhase(phase) {
		return fmt.Errorf("unsupported delivery phase %q", phase)
	}
	if phase == "green" {
		if strings.TrimSpace(redEvidence) == "" {
			return fmt.Errorf("green evidence requires its paired Red receipt")
		}
	} else if strings.TrimSpace(redEvidence) != "" {
		return fmt.Errorf("Red evidence is only valid for the Green phase")
	}

	current, err := decodeReceipt(evidence)
	if err != nil {
		return fmt.Errorf("decode %s receipt: %w", phase, err)
	}
	if current.Phase != phase {
		return fmt.Errorf("receipt phase %q does not match requested phase %q", current.Phase, phase)
	}
	if err := validateCommon(current, phase); err != nil {
		return err
	}
	if err := validateSingleProof(current, phase); err != nil {
		return err
	}

	switch phase {
	case "red":
		return validateRed(current.Red)
	case "green":
		prior, err := decodeReceipt(redEvidence)
		if err != nil {
			return fmt.Errorf("decode paired Red receipt: %w", err)
		}
		if prior.Phase != "red" {
			return fmt.Errorf("paired receipt phase must be red, got %q", prior.Phase)
		}
		if err := validateCommon(prior, "red"); err != nil {
			return fmt.Errorf("paired Red receipt: %w", err)
		}
		if err := validateSingleProof(prior, "red"); err != nil {
			return fmt.Errorf("paired Red receipt: %w", err)
		}
		if err := validateRed(prior.Red); err != nil {
			return fmt.Errorf("paired Red receipt: %w", err)
		}
		if err := validateGreen(current.Green); err != nil {
			return err
		}
		return validatePair(current, prior)
	case "verification":
		return validateVerification(current.Verification)
	case "resolution":
		return validateResolution(current.Resolution)
	case "draft":
		return validateDraft(current.Draft)
	case "merge":
		return validateMerge(current.Merge)
	case "release":
		return validateRelease(current.Release)
	default:
		return fmt.Errorf("unsupported delivery phase %q", phase)
	}
}

type receipt struct {
	SchemaVersion int           `json:"schema_version"`
	Phase         string        `json:"phase"`
	Scope         scope         `json:"scope"`
	Source        sourcePin     `json:"source"`
	Model         modelPin      `json:"model"`
	Red           *redProof     `json:"red,omitempty"`
	Green         *greenProof   `json:"green,omitempty"`
	Verification  *verification `json:"verification,omitempty"`
	Resolution    *resolution   `json:"resolution,omitempty"`
	Draft         *draft        `json:"draft,omitempty"`
	Merge         *merge        `json:"merge,omitempty"`
	Release       *release      `json:"release,omitempty"`
}

type scope struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type sourcePin struct {
	Revision   string `json:"revision"`
	TreeSHA256 string `json:"tree_sha256"`
}

type modelPin struct {
	Revision string `json:"revision"`
	SHA256   string `json:"sha256"`
	Approved bool   `json:"approved"`
}

type artifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type redProof struct {
	AcceptanceID  string   `json:"acceptance_id"`
	Acceptance    artifact `json:"acceptance"`
	TestID        string   `json:"test_id"`
	TestCommand   string   `json:"test_command"`
	TestSource    artifact `json:"test_source"`
	Result        string   `json:"result"`
	FailureClass  string   `json:"failure_class"`
	FailureReason string   `json:"failure_reason"`
	Run           artifact `json:"run"`
}

type greenProof struct {
	AcceptanceID   string   `json:"acceptance_id"`
	Acceptance     artifact `json:"acceptance"`
	TestID         string   `json:"test_id"`
	TestCommand    string   `json:"test_command"`
	TestSource     artifact `json:"test_source"`
	Result         string   `json:"result"`
	Run            artifact `json:"run"`
	RequiredChecks []check  `json:"required_checks"`
	Review         review   `json:"review"`
}

type check struct {
	Name     string   `json:"name"`
	Result   string   `json:"result"`
	Evidence artifact `json:"evidence"`
}

type review struct {
	Reviewer    string   `json:"reviewer"`
	Independent bool     `json:"independent"`
	Result      string   `json:"result"`
	Evidence    artifact `json:"evidence"`
}

type verification struct {
	CaseID   string   `json:"case_id"`
	Boundary string   `json:"boundary"`
	Result   string   `json:"result"`
	Expected string   `json:"expected"`
	Observed string   `json:"observed"`
	Evidence artifact `json:"evidence"`
}

type resolution struct {
	Target   string   `json:"target"`
	Method   string   `json:"method"`
	Result   string   `json:"result"`
	Claim    string   `json:"claim"`
	Evidence artifact `json:"evidence"`
}

type draft struct {
	ApprovedBase      string     `json:"approved_base"`
	ChangedPaths      []string   `json:"changed_paths"`
	Diff              artifact   `json:"diff"`
	Evidence          []artifact `json:"evidence"`
	FindingsDisclosed bool       `json:"findings_disclosed"`
	Findings          []string   `json:"findings"`
}

type merge struct {
	Traceability  check  `json:"traceability"`
	Integration   check  `json:"integration"`
	Qualification check  `json:"qualification"`
	Review        review `json:"review"`
}

type release struct {
	Production check `json:"production"`
	Platform   check `json:"platform"`
}

func decodeReceipt(contents string) (*receipt, error) {
	if strings.TrimSpace(contents) == "" {
		return nil, fmt.Errorf("receipt is empty")
	}
	if err := rejectDuplicateJSONKeys(contents); err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(strings.NewReader(contents))
	decoder.DisallowUnknownFields()
	var value receipt
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("invalid JSON receipt: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("receipt contains multiple JSON values")
		}
		return nil, fmt.Errorf("invalid trailing receipt data: %w", err)
	}
	return &value, nil
}

func rejectDuplicateJSONKeys(contents string) error {
	decoder := json.NewDecoder(strings.NewReader(contents))
	var readValue func() error
	readValue = func() error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		delimiter, isDelimiter := token.(json.Delim)
		if !isDelimiter {
			return nil
		}
		switch delimiter {
		case '{':
			seen := make(map[string]struct{})
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return err
				}
				key, ok := keyToken.(string)
				if !ok {
					return fmt.Errorf("invalid JSON object key")
				}
				if _, exists := seen[key]; exists {
					return fmt.Errorf("receipt contains duplicate JSON key %q", key)
				}
				seen[key] = struct{}{}
				if err := readValue(); err != nil {
					return err
				}
			}
			closing, err := decoder.Token()
			if err != nil || closing != json.Delim('}') {
				return fmt.Errorf("invalid JSON object")
			}
		case '[':
			for decoder.More() {
				if err := readValue(); err != nil {
					return err
				}
			}
			closing, err := decoder.Token()
			if err != nil || closing != json.Delim(']') {
				return fmt.Errorf("invalid JSON array")
			}
		default:
			return fmt.Errorf("unexpected JSON delimiter %q", delimiter)
		}
		return nil
	}
	if err := readValue(); err != nil {
		return fmt.Errorf("invalid JSON receipt: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("receipt contains multiple JSON values")
		}
		return fmt.Errorf("invalid trailing receipt data: %w", err)
	}
	return nil
}

func validateCommon(value *receipt, phase string) error {
	if value.SchemaVersion != schemaVersion {
		return fmt.Errorf("unsupported evidence schema version %d", value.SchemaVersion)
	}
	if value.Scope.ID == "" {
		return fmt.Errorf("%s evidence requires a task or stage scope id", phase)
	}
	if value.Scope.Kind != "task" && value.Scope.Kind != "stage" {
		return fmt.Errorf("%s evidence scope kind must be task or stage", phase)
	}
	if requiresTaskScope(phase) && value.Scope.Kind != "task" {
		return fmt.Errorf("%s evidence must be scoped to a task", phase)
	}
	if requiresStageScope(phase) && value.Scope.Kind != "stage" {
		return fmt.Errorf("%s evidence must be scoped to a stage", phase)
	}
	if !validRevision(value.Source.Revision) {
		return fmt.Errorf("%s evidence requires a 40- or 64-character source revision", phase)
	}
	if err := validSHA256("source tree", value.Source.TreeSHA256); err != nil {
		return fmt.Errorf("%s evidence: %w", phase, err)
	}
	if !validRevision(value.Model.Revision) {
		return fmt.Errorf("%s evidence requires a 40- or 64-character model revision", phase)
	}
	if err := validSHA256("model", value.Model.SHA256); err != nil {
		return fmt.Errorf("%s evidence: %w", phase, err)
	}
	if !value.Model.Approved {
		return fmt.Errorf("%s evidence requires an approved model pin", phase)
	}
	return nil
}

func validateSingleProof(value *receipt, phase string) error {
	present := 0
	for _, exists := range []bool{
		value.Red != nil, value.Green != nil, value.Verification != nil,
		value.Resolution != nil, value.Draft != nil, value.Merge != nil, value.Release != nil,
	} {
		if exists {
			present++
		}
	}
	if present != 1 {
		return fmt.Errorf("%s receipt must contain exactly one phase proof", phase)
	}
	valid := map[string]bool{
		"red": value.Red != nil, "green": value.Green != nil,
		"verification": value.Verification != nil, "resolution": value.Resolution != nil,
		"draft": value.Draft != nil, "merge": value.Merge != nil, "release": value.Release != nil,
	}
	if !valid[phase] {
		return fmt.Errorf("%s receipt contains a different phase proof", phase)
	}
	return nil
}

func validateRed(value *redProof) error {
	if value.AcceptanceID == "" || value.TestID == "" || value.TestCommand == "" || value.FailureReason == "" {
		return fmt.Errorf("Red evidence requires acceptance id, test id, command, and expected failure reason")
	}
	if value.Result != "fail" || value.FailureClass != "expected" {
		return fmt.Errorf("Red evidence must record the expected test failure")
	}
	if err := verifyArtifact("Red acceptance", value.Acceptance); err != nil {
		return err
	}
	if err := verifyArtifact("Red test source", value.TestSource); err != nil {
		return err
	}
	return verifyArtifact("Red test run", value.Run)
}

func validateGreen(value *greenProof) error {
	if value.AcceptanceID == "" || value.TestID == "" || value.TestCommand == "" {
		return fmt.Errorf("Green evidence requires acceptance id, test id, and command")
	}
	if value.Result != "pass" {
		return fmt.Errorf("Green evidence must record a passing paired test")
	}
	if err := verifyArtifact("Green acceptance", value.Acceptance); err != nil {
		return err
	}
	if err := verifyArtifact("Green test source", value.TestSource); err != nil {
		return err
	}
	if err := verifyArtifact("Green test run", value.Run); err != nil {
		return err
	}
	if len(value.RequiredChecks) == 0 {
		return fmt.Errorf("Green evidence requires at least one passing required check")
	}
	seen := make(map[string]bool, len(value.RequiredChecks))
	for _, check := range value.RequiredChecks {
		if check.Name == "" || check.Result != "pass" {
			return fmt.Errorf("Green required checks must be named and pass")
		}
		if seen[check.Name] {
			return fmt.Errorf("Green required check %q is duplicated", check.Name)
		}
		seen[check.Name] = true
		if err := verifyArtifact("Green check "+check.Name, check.Evidence); err != nil {
			return err
		}
	}
	return validateReview("Green", value.Review)
}

func validatePair(green, red *receipt) error {
	if green.Scope != red.Scope {
		return fmt.Errorf("Green and Red scope must match exactly")
	}
	if green.Model != red.Model {
		return fmt.Errorf("Green and Red approved model pins must match exactly")
	}
	g, r := green.Green, red.Red
	if g.AcceptanceID != r.AcceptanceID || g.Acceptance != r.Acceptance {
		return fmt.Errorf("Green must use the exact approved acceptance artifact from Red")
	}
	if g.TestID != r.TestID || g.TestCommand != r.TestCommand || g.TestSource != r.TestSource {
		return fmt.Errorf("Green must rerun the exact test identity and source recorded by Red")
	}
	return nil
}

func validateVerification(value *verification) error {
	if value.CaseID == "" || value.Boundary == "" || value.Expected == "" || value.Observed == "" {
		return fmt.Errorf("verification evidence requires a case, required boundary, expected outcome, and observation")
	}
	if value.Result != "pass" {
		return fmt.Errorf("verification evidence must record a pass")
	}
	return verifyArtifact("verification", value.Evidence)
}

func validateResolution(value *resolution) error {
	if value.Target == "" || value.Method == "" || value.Claim == "" {
		return fmt.Errorf("resolution evidence requires a specific target, method, and claim")
	}
	if value.Result != "pass" {
		return fmt.Errorf("resolution evidence must record a pass")
	}
	return verifyArtifact("resolution", value.Evidence)
}

func validateDraft(value *draft) error {
	if !validRevision(value.ApprovedBase) {
		return fmt.Errorf("draft evidence requires an approved base revision")
	}
	if len(value.ChangedPaths) == 0 {
		return fmt.Errorf("draft evidence requires a scoped diff path list")
	}
	seen := make(map[string]bool, len(value.ChangedPaths))
	for _, changed := range value.ChangedPaths {
		clean := filepath.ToSlash(filepath.Clean(changed))
		if changed == "" || filepath.IsAbs(changed) || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || clean != changed {
			return fmt.Errorf("draft changed path %q must be a clean repository-relative path", changed)
		}
		if seen[changed] {
			return fmt.Errorf("draft changed path %q is duplicated", changed)
		}
		seen[changed] = true
	}
	if err := verifyArtifact("draft diff", value.Diff); err != nil {
		return err
	}
	if len(value.Evidence) == 0 {
		return fmt.Errorf("draft evidence requires at least one linked verification artifact")
	}
	for i, item := range value.Evidence {
		if err := verifyArtifact(fmt.Sprintf("draft evidence %d", i+1), item); err != nil {
			return err
		}
	}
	if !value.FindingsDisclosed || value.Findings == nil {
		return fmt.Errorf("draft evidence must explicitly disclose findings, including an empty list")
	}
	for _, finding := range value.Findings {
		if strings.TrimSpace(finding) == "" {
			return fmt.Errorf("draft disclosed findings must not contain empty entries")
		}
	}
	return nil
}

func validateMerge(value *merge) error {
	if err := validateCheck("merge traceability", value.Traceability); err != nil {
		return err
	}
	if err := validateCheck("merge integration", value.Integration); err != nil {
		return err
	}
	if err := validateCheck("merge qualification", value.Qualification); err != nil {
		return err
	}
	return validateReview("merge", value.Review)
}

func validateRelease(value *release) error {
	if err := validateCheck("release production", value.Production); err != nil {
		return err
	}
	return validateCheck("release platform", value.Platform)
}

func validateCheck(label string, value check) error {
	if value.Name == "" || value.Result != "pass" {
		return fmt.Errorf("%s evidence must be named and pass", label)
	}
	return verifyArtifact(label, value.Evidence)
}

func validateReview(label string, value review) error {
	if value.Reviewer == "" || !value.Independent || value.Result != "pass" {
		return fmt.Errorf("%s requires a passing independent review with reviewer identity", label)
	}
	return verifyArtifact(label+" review", value.Evidence)
}

func verifyArtifact(label string, value artifact) error {
	if value.Path == "" || strings.Contains(value.Path, "://") || strings.IndexByte(value.Path, 0) >= 0 {
		return fmt.Errorf("%s evidence requires a local file path", label)
	}
	if err := validSHA256(label, value.SHA256); err != nil {
		return err
	}
	file, err := os.Open(value.Path)
	if err != nil {
		return fmt.Errorf("%s artifact %q: %w", label, value.Path, err)
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat %s artifact %q: %w", label, value.Path, err)
	}
	if !before.Mode().IsRegular() {
		return fmt.Errorf("%s artifact %q must be a regular local file", label, value.Path)
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return fmt.Errorf("read %s artifact %q: %w", label, value.Path, err)
	}
	after, err := file.Stat()
	if err != nil {
		return fmt.Errorf("restat %s artifact %q: %w", label, value.Path, err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return fmt.Errorf("%s artifact %q changed while it was being verified", label, value.Path)
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	if actual != value.SHA256 {
		return fmt.Errorf("%s artifact %q SHA-256 mismatch: recorded %s, found %s", label, value.Path, value.SHA256, actual)
	}
	return nil
}

func validSHA256(label, value string) error {
	if len(value) != sha256.Size*2 || strings.ToLower(value) != value {
		return fmt.Errorf("%s SHA-256 must be 64 lowercase hexadecimal characters", label)
	}
	if _, err := hex.DecodeString(value); err != nil {
		return fmt.Errorf("%s SHA-256 is invalid: %w", label, err)
	}
	return nil
}

func validRevision(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil && strings.ToLower(value) == value
}

func requiresTaskScope(phase string) bool {
	return phase == "red" || phase == "green" || phase == "verification"
}

func requiresStageScope(phase string) bool {
	return phase == "draft" || phase == "merge" || phase == "release"
}

func supportedPhase(phase string) bool {
	switch phase {
	case "red", "green", "verification", "resolution", "draft", "merge", "release":
		return true
	default:
		return false
	}
}
