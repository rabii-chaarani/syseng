package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
)

// N1ActivationMetadata is the validated, exact installer record for a
// protected activation. Canonical and Signature retain the signed bytes.
type N1ActivationMetadata struct {
	Spec                     InstallSpec
	Canonical, Signature     []byte
	Manifest, Spent, Receipt string
}

func NewN1ActivationMetadata(spec InstallSpec, root ed25519.PublicKey, signature []byte) (N1ActivationMetadata, error) {
	if spec.Verify(root, signature) != nil {
		return N1ActivationMetadata{}, ErrUnverified
	}
	canonical := spec.Bytes()
	return N1ActivationMetadata{
		Spec: spec.Frozen(), Canonical: canonical, Signature: bytes.Clone(signature), Manifest: Digest(canonical),
	}, nil
}

// ReadN1ActivationMetadata uses only the caller's transaction. Missing schema,
// an unspent or revoked activation, and any mismatch fail closed.
func ReadN1ActivationMetadata(ctx context.Context, tx *sql.Tx, project string, root ed25519.PublicKey) (N1ActivationMetadata, error) {
	if ctx == nil || tx == nil || project == "" {
		return N1ActivationMetadata{}, ErrUnverified
	}
	if err := ctx.Err(); err != nil {
		return N1ActivationMetadata{}, err
	}
	var canonical, signature []byte
	var manifest string
	var spent, receipt sql.NullString
	var revoked int
	err := tx.QueryRowContext(ctx, `SELECT m.spec,m.signature,a.manifest,a.spent,a.receipt,a.revoked
FROM main.n1_activation_manifest AS m JOIN main.activation AS a ON a.project=m.project
JOIN reservation.n1_latest j ON j.project=m.project AND j.manifest=a.manifest
WHERE m.project=?`, project).Scan(&canonical, &signature, &manifest, &spent, &receipt, &revoked)
	if err != nil || revoked != 0 || !spent.Valid || spent.String == "" || !receipt.Valid || receipt.String == "" {
		if ctx.Err() != nil {
			return N1ActivationMetadata{}, ctx.Err()
		}
		return N1ActivationMetadata{}, ErrUnverified
	}
	var spec InstallSpec
	if !bytes.HasPrefix(canonical, []byte(installSpecDomain)) || json.Unmarshal(canonical[len(installSpecDomain):], &spec) != nil ||
		!bytes.Equal(spec.Bytes(), canonical) || !n1Scoped(spec) || spec.Caller.ProjectId != project {
		return N1ActivationMetadata{}, ErrUnverified
	}
	metadata, err := NewN1ActivationMetadata(spec, root, signature)
	if err != nil || metadata.Manifest != manifest {
		return N1ActivationMetadata{}, ErrUnverified
	}
	metadata.Canonical = bytes.Clone(canonical)
	metadata.Spent = spent.String
	metadata.Receipt = receipt.String
	if err := ctx.Err(); err != nil {
		return N1ActivationMetadata{}, err
	}
	return metadata, nil
}
