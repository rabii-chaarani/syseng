package main

import (
	"database/sql"
)

func (p *graphPlan) build(tx *sql.Tx, base []planInputTask, s snapshot) error {
	if err := p.derive(tx, base, s); err != nil {
		return err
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
	return p.publish(tx)
}

func (p *graphPlan) publish(tx *sql.Tx) error {
	p.wireBehaviourDependencies()
	p.inheritRedConditions()
	if err := p.versioned(tx); err != nil {
		return err
	}
	if err := p.unresolvedReferences(); err != nil {
		return err
	}
	return p.saveNodes(tx)
}
