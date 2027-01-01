package projectRecords

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type examinationKey struct{}
type activeExaminationKey struct{}
type examinationWork struct {
	intake  string
	store   *PolicyStore
	attempt api.AgentAttempt
	scope   bc.EvidenceScope
	entered atomic.Bool
}

type examinationAccess struct {
	*examinationWork
	tx        *sql.Tx
	used      atomic.Bool
	committed bool
}

var errExamination = errors.New("unbound examination operation")

// Only the first policy reservation can serve the owner's Records exchange.
// Publication must acquire its own policy transaction.
func (s *PolicyStore) ExaminationWork(ctx context.Context, a api.AgentAttempt, scope bc.EvidenceScope) context.Context {
	if a.RequestFingerprint != nil {
		a.RequestFingerprint = new(*a.RequestFingerprint)
	}
	return context.WithValue(ctx, examinationKey{}, &examinationWork{store: s, attempt: a, scope: scope})
}

func (w *examinationWork) matchesAttempt(store *PolicyStore, a api.AgentAttempt) bool {
	return w != nil && w.store == store && reflect.DeepEqual(a, w.attempt)
}

// Keep the transaction private to the synchronous work callback.
func activeExamination(ctx context.Context, s *PolicyStore, a api.AgentAttempt, tx *sql.Tx) (context.Context, *examinationAccess) {
	w, _ := ctx.Value(examinationKey{}).(*examinationWork)
	if !w.matchesAttempt(s, a) || !w.entered.CompareAndSwap(false, true) {
		return ctx, nil
	}
	access := &examinationAccess{examinationWork: w, tx: tx}
	return context.WithValue(ctx, activeExaminationKey{}, access), access
}
