package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/planning/internal/gates"
	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

func annotate(tx *sql.Tx, t *taskSummary) error {
	enabled, err := installed(tx)
	if err != nil || !enabled {
		return err
	}
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM plan_nodes WHERE id=? AND active=0)", t.ID).Scan(&t.Superseded)
	if err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT p.prerequisite_id FROM prerequisites p JOIN plan_pending u ON u.id=p.prerequisite_id WHERE p.task_id=? ORDER BY p.position`, t.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var dep string
		if err := rows.Scan(&dep); err != nil {
			return err
		}
		t.Waiting = append(t.Waiting, dep)
	}
	t.Suspended = t.State == "claimed" && (t.Superseded || len(t.Waiting) > 0)
	return rows.Err()
}

func eligible(t taskSummary) error {
	if t.Superseded {
		return fmt.Errorf("%s has been superseded; inspect the current plan", t.ID)
	}
	if len(t.Waiting) > 0 {
		return fmt.Errorf("%s requires %s; show the prerequisite for required proof", t.ID, strings.Join(t.Waiting, ", "))
	}
	return nil
}

func guardTransition(tx *sql.Tx, r request, s snapshot) error {
	switch r.command {
	case "resume", "claim", "complete":
	default:
		return nil
	}
	t, err := taskDetail(tx, r.task)
	if err != nil {
		return err
	}
	if r.command == "complete" && t.State == "completed" {
		return nil
	}
	var approval bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM plan_nodes WHERE id=? AND kind='approval')", t.ID).Scan(&approval); err != nil {
		return err
	}
	if approval {
		return fmt.Errorf("restore approved model inputs before proceeding")
	}
	if err = eligible(t.taskSummary); err != nil {
		return err
	}
	if r.command == "resume" && (t.Agent == nil || *t.Agent != r.agent || t.State != "claimed") {
		return fmt.Errorf("resume requires an active claim by this owner")
	}
	if r.command != "complete" {
		return nil
	}
	for _, target := range nativequalification.Targets {
		if r.task == target.Full || r.task == target.Receipt {
			return nativequalification.ValidateCompletion(tx, r.task, r.evidence)
		}
	}
	phase := *t.Phase
	var kind string
	err = tx.QueryRow("SELECT kind FROM plan_nodes WHERE id=?", r.task).Scan(&kind)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if kind == "resolution" || kind == "blocker" || kind == "revalidation" {
		phase = "resolution"
	}
	if err := checkReceipt(tx, t, phase, r.evidence, r.redEvidence, s); err != nil {
		return err
	}
	var proof proofHeader
	if err = json.Unmarshal([]byte(r.evidence), &proof); err != nil {
		return err
	}
	if err := verifyTaskSource(s, proof); err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO plan_receipts VALUES(?,?,?,?)", t.ID, scopeHash(s, t.WorkItem), fingerprint([]byte(r.evidence)), r.redEvidence)
	return err
}

type proofHeader struct {
	Scope  struct{ ID string }
	Model  struct{ SHA256 string }
	Source struct {
		Revision string
		Tree     string `json:"tree_sha256"`
	}
	Draft struct {
		Base  string   `json:"approved_base"`
		Paths []string `json:"changed_paths"`
		Diff  struct{ SHA256 string }
	}
	Resolution struct {
		Target, Method string
		Evidence       struct{ Path, SHA256 string }
	}
}

func checkReceipt(tx *sql.Tx, t taskView, phase, evidence, redReplay string, s snapshot) error {
	var prior string
	if redReplay != "" && phase != "green" {
		return fmt.Errorf("only Green can supply a historical Red receipt")
	}
	if phase == "green" {
		if t.PairedTask == nil {
			return fmt.Errorf("missing paired Red for %s", t.ID)
		}
		if err := tx.QueryRow("SELECT coalesce(detail,'') FROM tasks WHERE id=? AND state='completed'", *t.PairedTask).Scan(&prior); err != nil {
			return err
		}
	}
	if redReplay != "" {
		if json.Valid([]byte(prior)) {
			return fmt.Errorf("cannot replace a recorded Red receipt")
		}
		var replay struct {
			Red struct {
				Acceptance struct {
					SHA string `json:"sha256"`
				}
				Run struct {
					SHA string `json:"sha256"`
				}
			}
		}
		if err := json.Unmarshal([]byte(redReplay), &replay); err != nil {
			return err
		}
		if replay.Red.Run.SHA != fingerprint([]byte(prior)) {
			return fmt.Errorf("historical Red receipt must bind the exact original evidence text as its run artifact")
		}
		prior = redReplay
	}
	if err := gates.Validate(phase, evidence, prior); err != nil {
		return err
	}
	var proof proofHeader
	if err := json.Unmarshal([]byte(evidence), &proof); err != nil {
		return err
	}
	scope := t.ID
	if phase == "red" && t.ImplementationTask != nil {
		scope = *t.ImplementationTask
	}
	if proof.Scope.ID != scope || !acceptsModel(tx, t.ID, proof.Model.SHA256, s) {
		return fmt.Errorf("receipt must match scope %s and model %s", scope, s.Approved["revision"])
	}
	if phase == "verification" {
		var v struct {
			Verification struct {
				Case     string `json:"case_id"`
				Boundary string
			}
		}
		if err := json.Unmarshal([]byte(evidence), &v); err != nil {
			return err
		}
		if len(t.VerificationCases) > 0 && !slices.Contains(t.VerificationCases, v.Verification.Case) && v.Verification.Case != t.ID {
			return fmt.Errorf("case outside scope of %s", t.ID)
		}
		if strings.HasSuffix(t.ID, ".check") && v.Verification.Boundary != "component-port" {
			return fmt.Errorf("component verification requires component-port evidence")
		}
	}
	if phase == "resolution" {
		return resolutionObservation(t, proof)
	}
	return nil
}

func (p *graphPlan) reviewReceipts(tx *sql.Tx, s snapshot) error {
	ids, err := stringsByRow(tx, "SELECT id FROM plan_receipts ORDER BY id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		t, err := taskDetail(tx, id)
		if err != nil {
			return err
		}
		if t.Evidence == nil {
			return fmt.Errorf("missing recorded evidence for %s", id)
		}
		var scope, digest, prior string
		if err = tx.QueryRow("SELECT scope,digest,prior FROM plan_receipts WHERE id=?", id).Scan(&scope, &digest, &prior); err != nil {
			return err
		}
		if fingerprint([]byte(*t.Evidence)) != digest {
			return fmt.Errorf("changed historical receipt %s", id)
		}
		var header struct{ Phase string }
		if err = json.Unmarshal([]byte(*t.Evidence), &header); err != nil {
			return err
		}
		if (header.Phase != "red" && scope != scopeHash(s, t.WorkItem)) || checkReceipt(tx, t, header.Phase, *t.Evidence, prior, s) != nil {
			p.requireProof(id, "Reverify invalidated evidence for "+id, s)
		}
	}
	return nil
}

func validateDelivery(tx *sql.Tx, r request, s snapshot) (any, error) {
	t, err := taskDetail(tx, r.task)
	if err != nil {
		return nil, err
	}
	if t.State != "completed" {
		return nil, fmt.Errorf("incomplete acceptance for %s", t.ID)
	}
	if err = eligible(t.taskSummary); err != nil {
		return nil, err
	}
	if err = gates.Validate(r.stage, r.evidence, ""); err != nil {
		return nil, err
	}
	var proof proofHeader
	if err = json.Unmarshal([]byte(r.evidence), &proof); err != nil {
		return nil, err
	}
	if proof.Scope.ID != t.ID || proof.Source.Revision != r.head || !acceptsModel(tx, t.ID, proof.Model.SHA256, s) {
		return nil, fmt.Errorf("stale delivery receipt for %s", t.ID)
	}
	if r.stage == "draft" && proof.Draft.Base != r.base {
		return nil, fmt.Errorf("draft base differs from approved base")
	}
	if err := verifyDeliveryModel(s.Root, r, proof); err != nil {
		return nil, err
	}
	if err := checkRevisionPair(s.Root, r, proof); err != nil {
		return nil, err
	}
	if r.stage != "draft" {
		component := canonicalComponent(t.WorkItem) + ".check"
		var verified int
		switch t.WorkItem {
		case "PlanGenerator", "GoCompiler", "Traceability", "DevBaseline", "GoVerification":
			component = t.ID
		case "Syseng":
			component = "Syseng.integrated-evidence"
		case "MacOSAppleSilicon", "WindowsX64":
			component = t.WorkItem + ".verify"
		}
		if err := tx.QueryRow("SELECT count(*) FROM tasks WHERE id=? AND state='completed' AND id NOT IN (SELECT id FROM plan_pending)", component).Scan(&verified); err != nil {
			return nil, err
		}
		if verified != 1 {
			return nil, fmt.Errorf("merge requires %s", component)
		}
	}
	if r.stage == "release" {
		full, err := taskDetail(tx, "Syseng.integrated-evidence")
		if err != nil {
			return nil, err
		}
		if full.State != "completed" || eligible(full.taskSummary) != nil {
			return nil, fmt.Errorf("release requires current integrated evidence")
		}
	}
	return map[string]string{"stage": r.stage, "task": r.task, "head": r.head, "base": r.base, "receipt": fingerprint([]byte(r.evidence))}, nil
}
