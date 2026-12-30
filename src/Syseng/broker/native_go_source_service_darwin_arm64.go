//go:build darwin && arm64

package broker

import (
	"context"
	"errors"

	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

// RunNativeGoSourceBroker starts the protected Go source session from trusted deployment input.
func RunNativeGoSourceBroker(ctx context.Context, cfg NativeGoSourceConfig, ready func() error) error {
	if ctx == nil || ready == nil {
		return errors.New("native source broker requires a context and readiness callback")
	}
	if err := validateNativeGoSourceConfig(cfg); err != nil {
		return err
	}
	reader, err := repositoryadapter.NewImmutableGitReader(cfg.GitExecutable, cfg.Snapshots)
	if err != nil {
		return err
	}
	if cfg.Examination == nil {
		err = reader.ValidateGoSourceConfiguration(ctx, cfg.ScratchParent, cfg.GoModule)
	} else {
		err = reader.ValidateModelScratch(ctx, cfg.ScratchParent)
	}
	if err != nil {
		return err
	}
	store, err := openNativeSourcePolicy(ctx, cfg)
	if err != nil {
		return err
	}
	defer store.Close()
	reportNativeDraftRuleAuthority(ctx, cfg, store, reader)
	providers := nativeGoProviders{
		reader: reader, sysml: cfg.SysMLExecutable, scratchParent: cfg.ScratchParent, goModule: cfg.GoModule,
	}
	return runNativeGoSourceServices(ctx, cfg, providers, store, ready)
}
