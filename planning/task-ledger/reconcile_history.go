package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// An active finding survives a release and subsequent scans. Only its own
// targeted evidence can close it. Archived task state is never rewritten.
func (p *graphPlan) revalidate(tx *sql.Tx, s snapshot) error {
	var previous string
	if err := tx.QueryRow("SELECT snapshot FROM plan_config WHERE id=1").Scan(&previous); err != nil {
		return err
	}
	var before snapshot
	if err := json.Unmarshal([]byte(previous), &before); err != nil {
		return err
	}
	if s.ManifestModel != s.Model || s.Approved["manifest"] != s.Files[".opensysml-go.json"] {
		for _, id := range []string{"Syseng.assemble.red", "Syseng.integrated-evidence"} {
			if _, ok := p.tasks[id]; ok {
				p.resolve(id, "model drift", "Reconcile approved model "+s.Model+" with generated manifest "+s.ManifestModel+" and prove the affected bindings.")
			}
		}
	}
	previousFindings, err := queryRows(tx, func(row scanner) (n node, err error) {
		err = row.Scan(&n.ID, &n.Parent, &n.Identity, &n.Outcome)
		return n, err
	}, "SELECT n.id,n.parent,n.identity,t.outcome FROM plan_nodes n JOIN tasks t ON n.id=t.id WHERE active=1 AND kind='revalidation'")
	if err != nil {
		return err
	}
	for _, n := range previousFindings {
		n.Kind = "revalidation"
		p.nodes[n.ID] = n
		p.depend(n.Parent, n.ID, "targeted revalidation")
		p.report.Reasons[n.ID] = n.Outcome
	}
	sameInputs := hashValue(before.Files) == hashValue(s.Files)
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if t.State != "completed" || p.retained[id] || t.Phase == nil || *t.Phase == "red" {
			continue
		}
		if before.Files != nil && !sameInputs && scopeHash(before, t.WorkItem) != scopeHash(s, t.WorkItem) {
			p.requireProof(id, "Recheck the original acceptance criteria against the changed inputs for "+id, s)
		}
	}
	return p.reviewReceipts(tx, s)
}

func (p *graphPlan) requireProof(id, reason string, s snapshot) {
	task := p.tasks[id]
	key := p.resolve(id, "targeted revalidation", reason+" Input digest "+scopeHash(s, task.WorkItem))
	n := p.nodes[key]
	n.Kind = "revalidation"
	p.nodes[key] = n
}

func canonicalComponent(owner string) string {
	local := owner[strings.LastIndex(owner, ".")+1:]
	if local == "" {
		return owner
	}
	return strings.ToUpper(local[:1]) + local[1:]
}

func scopeHash(s snapshot, group string) string {
	group = canonicalComponent(group)
	scoped := map[string]string{}
	for path, digest := range s.Files {
		lower := "/" + strings.ToLower(path) + "/"
		if strings.Contains(lower, "/"+strings.ToLower(group)+"/") || strings.HasPrefix(path, "model/") ||
			(group == "LocalBroker" && strings.Contains(lower, "/syseng/broker/")) ||
			(group == "OperationGateway" && strings.Contains(lower, "/syseng/broker/gateway/")) ||
			(group == "Syseng" && strings.Contains(lower, "/syseng/")) ||
			strings.HasPrefix(path, "go.") || strings.HasPrefix(path, "src/Syseng/model") && !strings.HasPrefix(path, "src/Syseng/modelAdapter") ||
			(group == "PlanGenerator" && strings.HasPrefix(path, "planning/")) {
			scoped[path] = digest
		}
	}
	return hashValue(scoped)
}

func reconcile(tx *sql.Tx, s snapshot, revision string) (planReport, error) {
	p, base, err := newGraph(tx)
	if err != nil {
		return planReport{}, err
	}
	p.report.Revision = revision
	p.report.Approved = s.Approved["revision"]
	p.report.Model = s.Model
	p.report.Source = hashValue(s.Files)
	p.report.Manifest = s.ManifestModel
	if err := tx.QueryRow("SELECT count(*) FROM tasks WHERE id NOT IN (SELECT task_id FROM task_subtasks)").Scan(&p.report.Missing); err != nil {
		return p.report, err
	}
	if err = p.build(tx, base, s); err != nil {
		return p.report, err
	}
	if err = p.accountForCoverage(tx); err != nil {
		return p.report, err
	}
	if _, err = applyTaskSubtasks(tx); err != nil {
		return p.report, err
	}
	p.report.Suspended, err = stringsByRow(tx, `SELECT id FROM tasks WHERE state='claimed' AND
 (id IN (SELECT id FROM plan_nodes WHERE active=0) OR id IN
 (SELECT task_id FROM prerequisites WHERE prerequisite_id IN (SELECT id FROM plan_pending))) ORDER BY id`)
	if err != nil {
		return p.report, err
	}
	encoded, err := json.Marshal(s)
	if err != nil {
		return p.report, err
	}
	result, err := tx.Exec("UPDATE plan_config SET snapshot=? WHERE id=1 AND snapshot<>?", string(encoded), string(encoded))
	if err != nil {
		return p.report, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return p.report, err
	}
	if updated != 0 || len(p.report.Added)+len(p.report.Superseded)+len(p.report.Edges)+len(p.report.Removed)+p.report.Missing > 0 {
		b, err := json.Marshal(p.report)
		if err != nil {
			return p.report, err
		}
		if _, err = tx.Exec("INSERT INTO plan_history(revision,changes) VALUES(?,?)", revision, string(b)); err != nil {
			return p.report, fmt.Errorf("record revision: %w", err)
		}
	}
	return p.report, nil
}
