package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
)

func (p *graphPlan) detach(tx *sql.Tx) error {
	existing, err := stringsByRow(tx, "SELECT id FROM plan_nodes")
	if err != nil {
		return err
	}
	for _, id := range existing {
		p.retained[id] = true
	}
	edges, err := queryRows(tx, func(row scanner) (pair [2]string, err error) { err = row.Scan(&pair[0], &pair[1]); return pair, err }, "SELECT consumer,producer FROM plan_edges")
	if err != nil {
		return err
	}
	for _, edge := range edges {
		deps := p.dependencies[edge[0]]
		pos := slices.Index(deps, edge[1])
		if pos < 0 {
			return fmt.Errorf("missing managed prerequisite %s -> %s", edge[0], edge[1])
		}
		p.dependencies[edge[0]] = slices.Delete(deps, pos, pos+1)
	}
	return nil
}

func (p *graphPlan) saveNodes(tx *sql.Tx) error {
	var serial, batch int
	if err := tx.QueryRow("SELECT coalesce(max(serial_order),0),coalesce(max(batch),0) FROM tasks").Scan(&serial, &batch); err != nil {
		return err
	}
	for _, id := range sortedIDs(p.retained) {
		if _, current := p.nodes[id]; current {
			continue
		}
		res, err := tx.Exec("UPDATE plan_nodes SET active=0 WHERE id=? AND active=1", id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			p.report.Superseded = append(p.report.Superseded, id)
		}
	}
	// Insert Green first because a Red has an immediate foreign key to it.
	for _, red := range []bool{false, true} {
		for _, id := range sortedIDs(p.nodes) {
			n := p.nodes[id]
			if (n.Kind == "red") != red {
				continue
			}
			if p.retained[id] {
				var identity string
				if err := tx.QueryRow("SELECT identity FROM plan_nodes WHERE id=?", id).Scan(&identity); err != nil {
					return err
				}
				if identity != n.Identity {
					return fmt.Errorf("changed definition under same ID: %s", id)
				}
				if _, err := tx.Exec("UPDATE plan_nodes SET active=1 WHERE id=? AND active=0", id); err != nil {
					return err
				}
				continue
			}
			phase := n.Kind
			var pair any
			if red {
				pair = strings.TrimSuffix(id, ".red")
			} else if phase != "green" {
				phase = "verification"
			}
			cases, err := json.Marshal(n.Cases)
			if err != nil {
				return err
			}
			serial++
			batch++
			_, err = tx.Exec(`INSERT INTO tasks(id,label,work_item,batch,batch_position,serial_order,outcome,model_elements,verification_cases,phase,implementation_task,expected_behavior,verification_tests)
 VALUES(?,?,?,?,1,?,?,'[]',?,?,?,?,'[]')`, id, n.Kind+" "+n.Parent, n.Owner, batch, serial, n.Outcome, string(cases), phase, pair, n.Outcome)
			if err != nil {
				return fmt.Errorf("enroll %s: %w", id, err)
			}
			if _, err = tx.Exec("INSERT INTO plan_nodes VALUES(?,?,?,?,1)", id, n.Parent, n.Kind, n.Identity); err != nil {
				return err
			}
			p.report.Added = append(p.report.Added, id)
		}
	}
	return nil
}

func (p *graphPlan) saveEdges(tx *sql.Tx) error {
	current, err := queryRows(tx, func(row scanner) (v link, err error) {
		err = row.Scan(&v.Consumer, &v.Producer, &v.Reason)
		return v, err
	}, "SELECT consumer,producer,reason FROM plan_edges ORDER BY 1,2")
	if err != nil {
		return err
	}
	for _, v := range current {
		k := [2]string{v.Consumer, v.Producer}
		if reason, ok := p.edges[k]; ok && reason == v.Reason {
			delete(p.edges, k)
			continue
		}
		if _, err := tx.Exec("DELETE FROM prerequisites WHERE task_id=? AND prerequisite_id=?", k[0], k[1]); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM plan_edges WHERE consumer=? AND producer=?", k[0], k[1]); err != nil {
			return err
		}
		p.report.Removed = append(p.report.Removed, v)
	}
	for k, reason := range p.edges {
		p.report.Edges = append(p.report.Edges, link{k[0], k[1], reason})
	}
	sort.Slice(p.report.Edges, func(i, j int) bool {
		a, b := p.report.Edges[i], p.report.Edges[j]
		if a.Consumer == b.Consumer {
			return a.Producer < b.Producer
		}
		return a.Consumer < b.Consumer
	})
	for _, v := range p.report.Edges {
		_, err := tx.Exec(`INSERT INTO prerequisites SELECT ?,?,coalesce(max(position),0)+1 FROM prerequisites WHERE task_id=?`, v.Consumer, v.Producer, v.Consumer)
		if err != nil {
			return fmt.Errorf("edge %s requires %s: %w", v.Consumer, v.Producer, err)
		}
		if _, err = tx.Exec("INSERT INTO plan_edges VALUES(?,?,?)", v.Consumer, v.Producer, v.Reason); err != nil {
			return err
		}
	}
	return verifyAmendedSchedule(tx)
}

func (p *graphPlan) build(tx *sql.Tx, base []discovery.Task, s snapshot) error {
	if err := p.detach(tx); err != nil {
		return err
	}
	p.outsideDelivery()
	for i, t := range base {
		base[i].Prerequisites = slices.Clone(p.dependencies[t.ID])
		if t.Phase != "green" {
			continue
		}
		// The aggregate may cite neighbouring cases for compatibility. Only
		// cases owned by its paired use-case Red describe independent behaviours.
		base[i].Cases = nil
		for _, dep := range p.dependencies[t.ID] {
			red, err := readTask(tx, dep)
			if err != nil {
				return err
			}
			if red.ImplementationTask == nil || *red.ImplementationTask != t.ID {
				continue
			}
			suffix := t.ID[strings.LastIndex(t.ID, ".")+1:]
			if len(suffix) != 4 || !strings.HasPrefix(suffix, "UC") {
				continue
			}
			for _, vc := range red.VerificationCases {
				if strings.HasPrefix(vc, "VC-"+suffix+"-") {
					base[i].Cases = append(base[i].Cases, vc)
				}
			}
			base[i].Prerequisites = slices.Clone(p.dependencies[dep])
		}
	}
	obligations, err := discovery.FromOwnedCases(base, []byte(s.Approved["inventory"]))
	if err != nil {
		return err
	}
	for _, o := range obligations {
		if err := p.contextualize(o); err != nil {
			return err
		}
	}
	p.contractRules()
	if err := p.scenarioBehaviours(); err != nil {
		return err
	}
	if err := p.traceCoverage([]byte(s.Approved["inventory"])); err != nil {
		return err
	}
	p.classify()
	if err := p.blockers(tx); err != nil {
		return err
	}
	if err := p.revalidate(tx, s); err != nil {
		return err
	}
	if err := p.checkApprovedScope(tx, s); err != nil {
		return err
	}
	p.wireBehaviourDependencies()
	p.inheritRedConditions()
	if err := p.versioned(tx); err != nil {
		return err
	}
	if err := p.unresolvedReferences(); err != nil {
		return err
	}
	if err := p.saveNodes(tx); err != nil {
		return err
	}
	for old, next := range p.report.Successors {
		task := p.tasks[old]
		if task.State != "claimed" || task.Agent == nil {
			continue
		}
		if current, ok := p.tasks[next]; ok && current.State == "claimed" && current.Agent != nil && *current.Agent == *task.Agent {
			continue
		}
		result, err := tx.Exec("UPDATE tasks SET state='claimed',agent=?,updated_at=? WHERE id=? AND state='pending'", *task.Agent, task.UpdatedAt, next)
		if err != nil {
			return err
		}
		if changed, _ := result.RowsAffected(); changed != 1 {
			return fmt.Errorf("conflicting successor claim for %s", next)
		}
	}
	return p.saveEdges(tx)
}
