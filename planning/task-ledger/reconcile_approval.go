package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var useCasePath = regexp.MustCompile(`(?:^|/)(UC[0-9]{2})(?:[._/]|$)`)

func approvedFiles(tx *sql.Tx, s snapshot, revisedRoot string, active bool) (map[string]string, error) {
	var pin string
	if err := tx.QueryRow("SELECT value FROM metadata WHERE name='model_revision'").Scan(&pin); err != nil {
		return nil, err
	}
	if active && revisedRoot == "" {
		var data string
		if err := tx.QueryRow("SELECT approved FROM plan_config WHERE id=1").Scan(&data); err != nil {
			return nil, err
		}
		var approved map[string]string
		if err := json.Unmarshal([]byte(data), &approved); err != nil {
			return nil, err
		}
		if approved["baseline"] != pin {
			return nil, fmt.Errorf("ledger approval changed; reconcile the approved baseline first")
		}
		return approved, nil
	}
	approved := s
	if revisedRoot != "" {
		other, err := capture(revisedRoot)
		if err != nil {
			return nil, err
		}
		if other.Model != pin {
			if err := integratedSnapshot(other); err != nil {
				return nil, err
			}
		}
		approved = other
	}
	baseline := pin
	if revisedRoot != "" {
		pin = approved.Model
	}
	if approved.Model == pin && approved.ManifestModel != pin {
		return nil, fmt.Errorf("approved manifest model does not match approved files")
	}
	if err := verifyGeneratedMembers(approved); err != nil {
		return nil, err
	}
	files := map[string]string{"baseline": baseline, "revision": pin, "manifest": approved.Files[".opensysml-go.json"], "inventory": string(approved.Manifest)}
	if approved.Model == pin {
		for k, v := range approved.Files {
			if strings.HasPrefix(k, "model/") && strings.HasSuffix(k, ".sysml") {
				files[k] = v
			}
		}
	}
	return files, nil
}

func (p *graphPlan) checkApprovedScope(tx *sql.Tx, s snapshot) error {
	manifestCurrent := s.Files[".opensysml-go.json"] == s.Approved["manifest"] && verifyGeneratedMembers(s) == nil
	if !manifestCurrent && s.ManifestModel == s.Approved["revision"] && verifyGeneratedMembers(s) == nil {
		// A legacy generator may have the same case roster but no binding catalogue.
		// Discover exclusively from the authenticated inventory; the old producer
		// cannot grant new bindings or bypass the delivery guard.
		manifestCurrent = sameCaseRoster(s.Manifest, []byte(s.Approved["inventory"]))
	}
	if manifestCurrent && s.Model == s.Approved["revision"] && s.Model == s.ManifestModel {
		return nil
	}
	changed := map[string]bool{}
	broad := !manifestCurrent || len(s.Approved) <= 3 || s.ManifestModel != s.Approved["revision"]
	for _, files := range []map[string]string{s.Approved, s.Files} {
		for path := range files {
			if !strings.HasPrefix(path, "model/") || !strings.HasSuffix(path, ".sysml") || s.Approved[path] == s.Files[path] {
				continue
			}
			if match := useCasePath.FindStringSubmatch(path); len(match) == 2 {
				changed[match[1]] = true
			} else {
				broad = true
			}
		}
	}
	// Require the trusted snapshot for affected product work. Only the ledger
	// amendment can restore this guard, never a self-asserted evidence payload.
	const root = "Syseng.integrated-evidence"
	if _, ok := p.tasks[root]; !ok {
		return nil
	}
	guard := p.resolve(root, "model approval", "Restore matching approved model and generated bindings before product execution. Recorded model "+s.Approved["revision"]+", observed "+s.Model+".")
	n := p.nodes[guard]
	n.Kind = "approval"
	p.nodes[guard] = n
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if p.retained[id] || t.State == "completed" || t.WorkItem == "PlanGenerator" {
			continue
		}
		view, err := readTask(tx, id)
		if err != nil {
			return err
		}
		if broad || affectedCase(id, view.VerificationCases, changed) {
			p.depend(id, guard, "unapproved model inputs")
		}
	}
	for _, n := range p.nodes {
		if n.Kind != "red" && n.Kind != "green" {
			continue
		}
		if broad || affectedCase(n.ID, n.Cases, changed) {
			p.depend(n.ID, guard, "unapproved model inputs")
		}
	}
	return nil
}

func affectedCase(id string, cases []string, changed map[string]bool) bool {
	for uc := range changed {
		if strings.Contains(id, uc) {
			return true
		}
		for _, c := range cases {
			if strings.HasPrefix(c, "VC-"+uc+"-") {
				return true
			}
		}
	}
	return false
}

func sameCaseRoster(left, right []byte) bool {
	var a, b struct {
		Verification []json.RawMessage
		Model        string
		NativeReplay bool
	}
	if json.Unmarshal(left, &a) != nil || json.Unmarshal(right, &b) != nil || len(a.Verification) == 0 {
		return false
	}
	return hashValue(a) == hashValue(b)
}
