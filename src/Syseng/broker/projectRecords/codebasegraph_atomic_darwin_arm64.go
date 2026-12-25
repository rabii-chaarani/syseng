//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"database/sql"
)

// The installer guard remains held through all three stores' commit.
// No independent SQLite opener can create or activate this policy.
func installN1Rows(ctx context.Context, conn *sql.Conn, s installation, signature []byte, candidate N1Candidate, inventory []byte, current func(context.Context) error) error {
	a := candidate.Anchor
	if current == nil || s.Caller.ProjectId != a.Project || s.State.Base.Scope.ProjectId != a.Project ||
		s.State.Base.Scope.SnapshotId != a.Snapshot || s.State.Base.ModelEntry != a.Entry ||
		candidate.Consent.VerifyPackage(a, candidate.Package, inventory) != nil {
		return errInstallation
	}
	return initializeFirstRows(ctx, conn, s, draftDigest(a.Root), func(tx *sql.Tx) error {
		if err := writeDraftRuleState(ctx, tx, a.Project, candidate.Package); err != nil {
			return err
		}
		if err := initN1Head(ctx, tx, s, a.TransitionDigest); err != nil {
			return err
		}
		if err := retainN1ActivationManifest(ctx, tx, s, a.Root, signature); err != nil {
			return err
		}
		return current(ctx)
	})
}
