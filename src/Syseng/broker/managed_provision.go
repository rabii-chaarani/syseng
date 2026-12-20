//go:build darwin && arm64

package broker

import (
	"context"
	"crypto/ed25519"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

// The installer and immutable registration are independent of user JSON.
func provisionManaged(ctx context.Context, root ed25519.PublicKey, s first.InstallSpec, sig []byte, reader *repo.ImmutableGitReader) error {
	s = s.Frozen()
	if err := checkInstallation(ctx, root, s, sig, reader); err != nil {
		return err
	}
	return records.ProvisionFirstUse(ctx, s, root)
}

func checkInstallation(ctx context.Context, root ed25519.PublicKey, s first.InstallSpec, sig []byte, reader *repo.ImmutableGitReader) error {
	if err := s.Verify(root, sig); err != nil {
		return err
	}
	if reader == nil {
		return first.ErrUnverified
	}
	data, err := reader.ReadFile(ctx, s.State.Base.Scope, s.State.Base.ModelEntry)
	if err != nil || first.Digest(data) != s.EntrySHA256 {
		return first.ErrUnverified
	}
	return nil
}
