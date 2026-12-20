package main

import (
	"database/sql"
	"encoding/json"
	"os"

	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

// Freeze only pre-activation structured Reds. The ordinary receipt gate still
// validates the original artifact, command, test, model and independent review.
const freezeLegacy = `
INSERT INTO metadata(name,value)
SELECT 'acceptance.legacy.'||r.implementation_task, proof.digest
FROM tasks r JOIN plan_receipts proof ON proof.id=r.id JOIN tasks g ON g.id=r.implementation_task
WHERE r.phase='red' AND r.state='completed' AND g.state!='completed' AND json_valid(r.detail);`

type coverageReceipt struct {
	Green struct {
		Checks []struct {
			Name     string
			Evidence struct{ SHA256 string }
		} `json:"required_checks"`
		Review struct{ Evidence struct{ Path, SHA256 string } }
	}
}

func equivalentCoverage(tx *sql.Tx, b *acceptance.Brief, r request) bool {
	if b == nil || r.command != "complete" || b.Scope != r.task || r.redEvidence != "" {
		return false
	}
	var prior string
	err := tx.QueryRow(`SELECT m.value FROM metadata m JOIN plan_receipts proof ON proof.digest=m.value JOIN tasks t ON t.id=proof.id
 WHERE m.name=? AND t.implementation_task=? AND t.phase='red' AND t.state='completed'`, "acceptance.legacy."+b.Scope, b.Scope).Scan(&prior)
	if err != nil {
		return false
	}
	var receipt coverageReceipt
	if json.Unmarshal([]byte(r.evidence), &receipt) != nil {
		return false
	}
	for _, check := range receipt.Green.Checks {
		if check.Name == "approved-criteria:"+b.ID && check.Evidence.SHA256 == b.ID {
			return receipt.reviewed(b.ID, prior)
		}
	}
	return false
}

func (r coverageReceipt) reviewed(id, red string) bool {
	evidence := r.Green.Review.Evidence
	info, err := os.Stat(evidence.Path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	data, err := os.ReadFile(evidence.Path)
	if err != nil || fingerprint(data) != evidence.SHA256 {
		return false
	}
	var review struct {
		Acceptance string `json:"acceptance_id"`
		Red        string `json:"red_sha256"`
		Equivalent bool
	}
	return json.Unmarshal(data, &review) == nil && review.Acceptance == id && review.Red == red && review.Equivalent
}
