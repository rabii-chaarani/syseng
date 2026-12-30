package firstneeds

import (
	"context"
	"database/sql"
	"encoding/json"
)

func admissionRef(q Request) string {
	body, _ := json.Marshal(struct{ Invocation, Attempt, Fingerprint string }{
		q.Interview.Exchange.InvocationId, q.Interview.AdmittedAttemptId, q.Interview.InterviewFingerprint})
	return "bound:" + Digest(body)
}

func (c *Controller) claimAttempt(ctx context.Context, q Request) error {
	tx, err := c.control.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	release, err := c.effect(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err = c.inspect(ctx, tx); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO observed VALUES(?),(?)", "attempt:"+q.Interview.AdmittedAttemptId, admissionRef(q))
	if err != nil {
		return err
	}
	return tx.Commit()
}

func checkAdmission(ctx context.Context, tx *sql.Tx, q Request) error {
	var found int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM observed WHERE id=?", admissionRef(q)).Scan(&found)
	if err != nil || found != 1 {
		return ErrUnverified
	}
	return nil
}
