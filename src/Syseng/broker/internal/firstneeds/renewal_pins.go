package firstneeds

import (
	"context"
	"database/sql"
)

// Use distinct key domains in the existing one-use registry. A key cannot
// return even on the other channel or after subsequent renewals.
func pinRoles(ctx context.Context, tx *sql.Tx, query string, s InstallSpec) error {
	_, err := tx.ExecContext(ctx, query, "role:"+Digest(s.Roles[0].Public), "role:"+Digest(s.Roles[1].Public))
	return err
}

// PinInstallation is called only within the original multi-store install.
// A legacy store missing the installer pin is not eligible for renewal.
func PinInstallation(ctx context.Context, tx *sql.Tx, issuer string, s InstallSpec) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO controller.observed(id) VALUES(?)", "installer:"+issuer); err != nil {
		return err
	}
	return pinRoles(ctx, tx, "INSERT INTO controller.observed(id) VALUES(?),(?)", s)
}
